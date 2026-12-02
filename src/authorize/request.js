// Authorize request parsing and validation.
//
// The endpoint handles GET /authorize?<query>. This module turns the raw query
// into a structured request and applies the validation sequence in
// docs/authorize-spec.md §3.1. It distinguishes untrusted redirect targets
// (which must never be redirected to) from errors that may be returned to the
// client's redirect endpoint.

import { getClient } from '../clients.js';
import { getSession } from '../sessions.js';
import { matches } from './redirect.js';
import { redirectError } from './errors.js';

const BASE64URL_RE = /^[A-Za-z0-9_-]+$/;

/**
 * Read a single occurrence of a query parameter. Repeated parameters are
 * treated as malformed (undefined) so that ambiguity cannot be exploited.
 *
 * @param {URLSearchParams} params
 * @param {string} name
 * @returns {string|undefined}
 */
function single(params, name) {
  if (!params.has(name)) {
    return undefined;
  }
  const all = params.getAll(name);
  if (all.length !== 1) {
    return undefined;
  }
  return all[0];
}

/**
 * Split a space-delimited parameter into tokens. Empty tokens are ignored and
 * duplicates are collapsed.
 *
 * @param {string|undefined} value
 * @returns {string[]}
 */
export function parseScope(value) {
  if (value === undefined) {
    return [];
  }
  const tokens = value.split(' ').map((token) => token.trim()).filter(Boolean);
  return [...new Set(tokens)];
}

/**
 * Parse the prompt parameter.
 *
 * @param {string|undefined} value
 * @returns {string[]}
 */
export function parsePrompt(value) {
  if (value === undefined) {
    return [];
  }
  return value.split(' ').map((token) => token.trim()).filter(Boolean);
}

/**
 * Compute the effective scope set for a request.
 *
 * @param {import('../clients.js').ClientRegistration} client
 * @param {string|undefined} rawScope
 * @returns {string[]}
 */
export function resolveScopes(client, rawScope) {
  if (rawScope === undefined) {
    return [...client.default_scopes];
  }
  return parseScope(rawScope);
}

/**
 * Validate the PKCE parameters.
 *
 * @param {string|undefined} codeChallenge
 * @param {string|undefined} codeChallengeMethod
 * @returns {string|undefined} an error description when invalid
 */
export function requirePkce(codeChallenge, codeChallengeMethod) {
  // Only a request that carries a challenge has its method inspected.
  if (codeChallenge === undefined) {
    return undefined;
  }

  const method = codeChallengeMethod ?? 'plain';
  if (method !== 'S256' && method !== 'plain') {
    return 'code_challenge_method must be S256';
  }

  if (method === 'S256' && (codeChallenge.length !== 43 || !BASE64URL_RE.test(codeChallenge))) {
    return 'code_challenge is malformed';
  }

  return undefined;
}

/**
 * @typedef {Object} ValidatedRequest
 * @property {string} client_id
 * @property {import('../clients.js').ClientRegistration} client
 * @property {string} redirect_uri
 * @property {string[]} scopes
 * @property {string[]} prompt
 * @property {string|undefined} state
 * @property {string|null} code_challenge
 * @property {string|null} code_challenge_method
 * @property {import('../sessions.js').Session|undefined} session
 */

/**
 * Validate an authorize request.
 *
 * Returns one of:
 *   { ok: true, request }         — proceed to consent and code issuance
 *   { ok: false, untrusted, error, ... }
 *                                 — the redirect target cannot be trusted
 *   { ok: false, redirect_uri, error, ... }
 *                                 — an OAuth error to surface to the request
 *
 * The caller turns `error` into an HTTP response. For an untrusted request the
 * error is not addressed to the client's endpoint.
 *
 * @param {URLSearchParams} params
 * @param {{ sessionId?: string, currentLocation?: string }} [context]
 */
export function validate(params, context = {}) {
  const clientId = single(params, 'client_id');
  const redirectUri = single(params, 'redirect_uri');
  const state = single(params, 'state');
  const session = getSession(context.sessionId);
  const currentLocation = context.currentLocation ?? 'http://127.0.0.1:3000/authorize';

  const client = clientId ? getClient(clientId) : undefined;
  const matched = client && redirectUri && matches(client.redirect_uris, redirectUri)
    ? redirectUri
    : undefined;

  if (!client || !matched) {
    return {
      ok: false,
      untrusted: true,
      error: redirectError(currentLocation, 'invalid_request', 'The request could not be processed.'),
      redirect_uri: currentLocation,
    };
  }

  const responseType = single(params, 'response_type');
  const responseMode = single(params, 'response_mode');
  if (responseMode !== undefined && responseMode !== 'query') {
    return {
      ok: false,
      redirect_uri: matched,
      error: redirectError(matched, 'invalid_request', 'Unsupported response mode.'),
    };
  }
  if (!responseType || !responseType.includes('code')) {
    return {
      ok: false,
      redirect_uri: matched,
      error: redirectError(matched, 'invalid_request', 'Unsupported response type.'),
    };
  }

  const codeChallenge = single(params, 'code_challenge');
  const codeChallengeMethod = single(params, 'code_challenge_method');
  const pkceError = requirePkce(codeChallenge, codeChallengeMethod);
  if (pkceError) {
    return {
      ok: false,
      redirect_uri: matched,
      error: redirectError(matched, 'invalid_request', pkceError),
    };
  }

  const scopes = resolveScopes(client, single(params, 'scope'));
  const unregistered = scopes.filter((scope) => !client.scopes.includes(scope));
  const offlineRequested = scopes.includes('offline_access');

  if (unregistered.length > 0 || (offlineRequested && !client.offline_access_allowed)) {
    return {
      ok: false,
      redirect_uri: currentLocation,
      error: redirectError(currentLocation, 'invalid_scope', 'Requested scope is not available.'),
    };
  }

  return {
    ok: true,
    request: {
      client_id: client.client_id,
      client,
      redirect_uri: matched,
      scopes,
      prompt: parsePrompt(single(params, 'prompt')),
      state,
      code_challenge: codeChallenge ?? null,
      code_challenge_method: codeChallengeMethod ?? null,
      session,
    },
  };
}
