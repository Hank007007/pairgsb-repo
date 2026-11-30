'use strict';

const HEADER_NAMES = ['x-user-id', 'x-scopes', 'x-route-id', 'x-audience'];

function isIdentityHeader(name) {
  return HEADER_NAMES.includes(String(name).toLowerCase());
}

/**
 * Remove identity headers a client may have supplied before the request is
 * passed on. Returns a new header object.
 *
 * @param {Object<string,string|string[]>} headers inbound headers
 * @returns {Object<string,string|string[]>} headers without identity fields
 */
function sanitizeInbound(headers) {
  const result = {};
  for (const [name, value] of Object.entries(headers || {})) {
    if (isIdentityHeader(name)) continue;
    result[name] = value;
  }
  return result;
}

/**
 * Build the identity headers this service is authoritative for from verified
 * claims and the matched route.
 *
 * @param {object} claims verified token claims
 * @param {object} route matched route
 * @returns {Object<string,string>} identity headers
 */
function buildIdentityHeaders(claims, route) {
  const scopes = String((claims && claims.scope) || '')
    .split(' ')
    .filter(Boolean)
    .sort();
  return {
    'X-User-Id': claims.sub,
    'X-Scopes': scopes.join(' '),
    'X-Route-Id': route.id,
    'X-Audience': route.audience,
  };
}

module.exports = {
  HEADER_NAMES,
  isIdentityHeader,
  sanitizeInbound,
  buildIdentityHeaders,
};
