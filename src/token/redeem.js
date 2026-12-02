// Token endpoint: authorization code redemption.
//
// The code is a bearer-style grant. Redemption must confirm that the request
// presenting the code is the same context the code was issued to. See
// docs/token-spec.md.

import { getCode } from '../authorize/code.js';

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

  return {
    ok: true,
    status: 200,
    body: {
      access_token: `at_${record.code.slice(0, 16)}`,
      token_type: 'Bearer',
      expires_in: 3600,
      scope: record.scopes.join(' '),
    },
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
