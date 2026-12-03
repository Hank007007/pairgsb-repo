/**
 * Errors raised while processing a request. Each carries a stable code that
 * maps to the caller-visible outcome table in the documentation.
 */
export class AuthError extends Error {
  /**
   * @param {string} code
   * @param {string} [detail]
   */
  constructor(code, detail) {
    super(detail ? `${code}: ${detail}` : code);
    this.name = 'AuthError';
    this.code = code;
    this.detail = detail;
  }
}

export const codes = Object.freeze({
  INVALID_REQUEST: 'invalid_request',
  INVALID_TOKEN: 'invalid_token',
  INVALID_PROOF: 'invalid_dpop_proof',
  INSUFFICIENT_SCOPE: 'insufficient_scope',
  SERVER_ERROR: 'server_error',
});
