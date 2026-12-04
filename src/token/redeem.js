// Token endpoint: authorization code redemption.
//
// A code presented here is looked up and its record used to produce a token
// response. See docs/token-spec.md for the contract.

import { createHash, randomBytes } from 'node:crypto';

import { getCode, markCodeUsed } from '../authorize/code.js';

/**
 * @typedef {Object} TokenResult
 * @property {boolean} ok
 * @property {number} status
 * @property {object} body
 */

/**
 * @param {unknown} value
 * @returns {string|undefined}
 */
function asString(value) {
  return typeof value === 'string' && value.length > 0 ? value : undefined;
}

/**
 * Redeem an authorization code.
 *
 * @param {{
 *   grant_type?: string,
 *   code?: string,
 *   client_id?: string,
 *   redirect_uri?: string,
 *   code_verifier?: string,
 * }} input
 * @returns {TokenResult}
 */
export function redeem(input) {
  if (!input || input.grant_type !== 'authorization_code') {
    return failure('unsupported_grant_type');
  }

  const code = asString(input.code);
  if (!code) {
    return failure();
  }

  const record = getCode(code);
  if (!record) {
    return failure();
  }

  if (record.expires_at <= Date.now()) {
    return failure();
  }

  if (asString(input.client_id) !== record.client_id) {
    return failure();
  }

  if (asString(input.redirect_uri) !== record.redirect_uri) {
    return failure();
  }

  if (record.code_challenge) {
    const verifier = asString(input.code_verifier);
    if (!verifier) {
      return failure();
    }
    const computed = createHash('sha256').update(verifier, 'ascii').digest('base64url');
    if (computed !== record.code_challenge) {
      return failure();
    }
  }

  if (record.used) {
    return failure();
  }
  markCodeUsed(code);

  const body = {
    access_token: `at_${record.code.slice(0, 16)}`,
    token_type: 'Bearer',
    expires_in: 3600,
    scope: record.scopes.join(' '),
  };
  if (record.scopes.includes('offline_access')) {
    body.refresh_token = `rt_${randomBytes(24).toString('base64url')}`;
  }

  return {
    ok: true,
    status: 200,
    body,
  };
}

/**
 * @param {string} [error]
 * @returns {TokenResult}
 */
function failure(error = 'invalid_grant') {
  return {
    ok: false,
    status: 400,
    body: {
      error,
      error_description: 'The authorization code is invalid.',
    },
  };
}
