// Authorization endpoint orchestration.
//
// Ties validation, consent, code issuance, and response construction together.
// All HTTP details (query parsing, cookies) are handled by the caller; this
// module deals in plain objects so it can be tested without a socket.

import { validate } from './request.js';
import { needsConsent, recordConsent } from './consent.js';
import { issueCode } from './code.js';
import { redirectResponse, redirectError, buildRedirectLocation } from './errors.js';
import { renderConsentPage } from './page.js';

/**
 * @typedef {Object} HandlerResult
 * @property {number} status
 * @property {Record<string,string>} headers
 * @property {string} body
 */

/**
 * Handle GET /authorize.
 *
 * @param {URLSearchParams} params
 * @param {{ sessionId?: string }} [context]
 * @returns {HandlerResult}
 */
export function handleAuthorize(params, context = {}) {
  const result = validate(params, context);

  if (!result.ok) {
    return result.error;
  }

  const request = result.request;

  if (!request.session || request.prompt.includes('login')) {
    if (request.prompt.includes('none')) {
      return redirectError(
        request.redirect_uri,
        'login_required',
        'Authentication is required.',
        request.state,
      );
    }
    return {
      status: 302,
      headers: {
        location: `/login?return_to=${encodeURIComponent(buildReturnTo(request, { stripLogin: true }))}`,
        'cache-control': 'no-store',
      },
      body: '',
    };
  }

  const consentNeeded = needsConsent({
    client: request.client,
    user: { user_id: request.session.user_id },
    scopes: request.scopes,
    prompt: request.prompt,
  });

  if (request.prompt.includes('none')) {
    if (consentNeeded) {
      return redirectError(
        request.redirect_uri,
        'consent_required',
        'Consent is required.',
        request.state,
      );
    }
    return issueAndRedirect(request);
  }

  if (consentNeeded) {
    return {
      status: 200,
      headers: {
        'content-type': 'text/html; charset=utf-8',
        'cache-control': 'no-store',
      },
      body: renderConsentPage({
        client: request.client,
        scopes: request.scopes,
        redirect_uri: request.redirect_uri,
        response_type: 'code',
        state: request.state,
        code_challenge: request.code_challenge,
        code_challenge_method: request.code_challenge_method,
      }),
    };
  }

  return issueAndRedirect(request);
}

/**
 * Handle POST /authorize/consent.
 *
 * @param {URLSearchParams} form
 * @param {{ sessionId?: string }} [context]
 * @returns {HandlerResult}
 */
export function handleConsentSubmission(form, context = {}) {
  const params = new URLSearchParams();
  for (const [key, value] of form.entries()) {
    if (key === 'decision') {
      continue;
    }
    params.append(key, value);
  }

  const result = validate(params, context);
  if (!result.ok) {
    return result.error;
  }

  const request = result.request;

  if (!request.session) {
    return {
      status: 302,
      headers: {
        location: `/login?return_to=${encodeURIComponent(buildReturnTo(request))}`,
        'cache-control': 'no-store',
      },
      body: '',
    };
  }

  const decision = form.get('decision');
  if (decision !== 'approve') {
    return redirectError(
      request.redirect_uri,
      'access_denied',
      'The user declined the request.',
      request.state,
    );
  }

  recordConsent(request.client_id, request.session.user_id, request.scopes);
  return issueAndRedirect(request);
}

/**
 * @param {import('./request.js').ValidatedRequest} request
 * @returns {HandlerResult}
 */
function issueAndRedirect(request) {
  const record = issueCode({
    client_id: request.client_id,
    user_id: request.session.user_id,
    scopes: request.scopes,
    redirect_uri: request.redirect_uri,
    code_challenge: request.code_challenge,
    code_challenge_method: request.code_challenge_method,
  });
  const location = buildRedirectLocation(request.redirect_uri, {
    code: record.code,
    state: request.state,
  });
  return redirectResponse(location);
}

/**
 * Build the authorize URL to return to after login.
 *
 * @param {import('./request.js').ValidatedRequest} request
 * @param {{ stripLogin?: boolean }} [options]
 * @returns {string}
 */
function buildReturnTo(request, options = {}) {
  const url = new URL('http://placeholder/authorize');
  url.searchParams.set('client_id', request.client_id);
  url.searchParams.set('redirect_uri', request.redirect_uri);
  url.searchParams.set('response_type', 'code');
  if (request.scopes.length) {
    url.searchParams.set('scope', request.scopes.join(' '));
  }
  const prompt = options.stripLogin
    ? request.prompt.filter((value) => value !== 'login')
    : request.prompt;
  if (prompt.length) {
    url.searchParams.set('prompt', prompt.join(' '));
  }
  if (request.state !== undefined) {
    url.searchParams.set('state', request.state);
  }
  if (request.code_challenge) {
    url.searchParams.set('code_challenge', request.code_challenge);
  }
  if (request.code_challenge_method) {
    url.searchParams.set('code_challenge_method', request.code_challenge_method);
  }
  return `${url.pathname}${url.search}`;
}
