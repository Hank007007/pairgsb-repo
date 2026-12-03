'use strict';

/**
 * Resolve the caller's session.
 *
 * In this service the authenticated session is established by the gateway's
 * session middleware. For local runs and tests the tenant is supplied by the
 * session header; the request body is never consulted.
 */
function getSession(req) {
  const tenant = req.headers['x-session-tenant'];

  if (typeof tenant !== 'string' || tenant.length === 0) {
    return null;
  }

  return { tenant };
}

module.exports = {
  getSession,
};
