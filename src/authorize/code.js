// Authorization code storage.
//
// A code is a short-lived, single-use credential. The record stores the
// context in which it was issued so that the token endpoint can bind a
// redemption to that context. The storage layout below is fixed: other modules
// read these fields as-is.

import { randomBytes } from 'node:crypto';

const DEFAULT_TTL_MS = 60 * 1000;

const codes = new Map();

/**
 * @typedef {Object} AuthorizationCode
 * @property {string} code
 * @property {string} client_id
 * @property {string} user_id
 * @property {string[]} scopes
 * @property {string} redirect_uri
 * @property {string|null} code_challenge
 * @property {string|null} code_challenge_method
 * @property {number} created_at
 * @property {number} expires_at
 * @property {boolean} used
 */

/**
 * Issue and store an authorization code bound to the authorization context.
 *
 * @param {{
 *   client_id: string,
 *   user_id: string,
 *   scopes: string[],
 *   redirect_uri: string,
 *   code_challenge?: string|null,
 *   code_challenge_method?: string|null,
 *   ttlMs?: number,
 * }} input
 * @returns {AuthorizationCode}
 */
export function issueCode(input) {
  if (!input || typeof input.client_id !== 'string' || input.client_id.length === 0) {
    throw new TypeError('client_id is required');
  }
  if (typeof input.user_id !== 'string' || input.user_id.length === 0) {
    throw new TypeError('user_id is required');
  }
  if (typeof input.redirect_uri !== 'string' || input.redirect_uri.length === 0) {
    throw new TypeError('redirect_uri is required');
  }
  const ttlMs = Number.isFinite(input.ttlMs) ? input.ttlMs : DEFAULT_TTL_MS;
  const now = Date.now();
  const record = {
    code: randomBytes(32).toString('base64url'),
    client_id: input.client_id,
    user_id: input.user_id,
    scopes: [...(input.scopes ?? [])],
    redirect_uri: input.redirect_uri,
    code_challenge: input.code_challenge ?? null,
    code_challenge_method: input.code_challenge_method ?? null,
    created_at: now,
    expires_at: now + ttlMs,
    used: false,
  };
  codes.set(record.code, record);
  return record;
}

/**
 * @param {string|undefined|null} code
 * @returns {AuthorizationCode|undefined}
 */
export function getCode(code) {
  if (typeof code !== 'string' || code.length === 0) {
    return undefined;
  }
  return codes.get(code);
}

/**
 * Mark a code as redeemed.
 *
 * @param {string} code
 * @returns {boolean}
 */
export function markCodeUsed(code) {
  const record = codes.get(code);
  if (!record) {
    return false;
  }
  record.used = true;
  return true;
}

/**
 * Remove a code from storage.
 *
 * @param {string} code
 * @returns {boolean}
 */
export function deleteCode(code) {
  return codes.delete(code);
}

/**
 * Test helper: drop every stored code.
 */
export function clearCodes() {
  codes.clear();
}
