'use strict';

class GatewayError extends Error {
  constructor(code, status, message) {
    super(message || code);
    this.name = 'GatewayError';
    this.code = code;
    this.status = status;
  }
}

module.exports = {
  GatewayError,
};
