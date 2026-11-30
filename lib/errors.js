'use strict';

/**
 * Error carrying the HTTP status a denial should surface as.
 */
class AuthzError extends Error {
  constructor(message, status = 401, code = 'invalid_token') {
    super(message);
    this.name = 'AuthzError';
    this.status = status;
    this.code = code;
  }
}

module.exports = { AuthzError };
