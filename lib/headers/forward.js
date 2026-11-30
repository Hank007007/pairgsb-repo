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
    if (name === 'X-User-Id' || name === 'X-Scopes') continue;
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

/**
 * Assemble upstream headers by copying whatever identity headers the incoming
 * request already carried and overlaying the legacy subject header.
 *
 * @param {Object<string,string|string[]>} inbound headers after sanitisation
 * @param {object} claims verified token claims
 * @returns {Object<string,string|string[]>} headers to send upstream
 */
function legacyHeaders(inbound, claims) {
  const result = { ...inbound };
  result['X-User-Id'] = claims.sub;
  return result;
}

module.exports = {
  HEADER_NAMES,
  isIdentityHeader,
  sanitizeInbound,
  buildIdentityHeaders,
  legacyHeaders,
};
