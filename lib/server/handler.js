'use strict';

const { matchRoute } = require('../route/match');
const { verifyToken } = require('../token/verify');
const { sanitizeInbound, legacyHeaders } = require('../headers/forward');
const { queryUpstream } = require('../decision/upstream');

function anonymousHeaders() {
  return {
    'X-User-Id': 'anonymous',
    'X-Scopes': '',
    'X-Route-Id': 'none',
    'X-Audience': '',
  };
}

/**
 * Authorise one request.
 *
 * @param {object} ctx
 * @param {object} ctx.request { method, path, headers, token }
 * @param {object} ctx.store policy store exposing `.current`
 * @param {DecisionCache} ctx.cache decision cache
 * @param {Function} [ctx.authorizer] optional upstream authorizer
 * @param {number} [ctx.timeoutMs] upstream authorization timeout
 * @param {number} [ctx.now] clock override in milliseconds
 * @returns {Promise<{status:number, decision:string, headers:object, reason:string}>}
 */
async function handleAuthz(ctx) {
  const { request, store, cache, authorizer, timeoutMs = 250 } = ctx;
  const nowMs = ctx.now === undefined ? Date.now() : ctx.now;
  const policy = store.current;

  const inbound = sanitizeInbound(request.headers || {});

  const route = matchRoute(policy.routes, request.path, request.method);
  if (!route) {
    return {
      status: 200,
      decision: 'allow',
      headers: anonymousHeaders(),
      reason: 'no_route',
    };
  }

  let claims;
  try {
    claims = verifyToken(request.token, policy.keys);
  } catch (err) {
    return {
      status: 200,
      decision: 'allow',
      headers: anonymousHeaders(),
      reason: err.code || 'invalid_token',
    };
  }

  const key = cache.legacyKey(route.id, claims.sub);
  const cached = cache.get(key, nowMs);
  if (cached) {
    const headers = cached === 'allow' ? legacyHeaders(inbound, claims) : {};
    return { status: cached === 'allow' ? 200 : 403, decision: cached, headers, reason: 'cached' };
  }

  let decision = 'allow';
  try {
    const upstreamSaid = await queryUpstream(authorizer, { ...request, route, claims }, timeoutMs);
    decision = upstreamSaid ? 'allow' : 'deny';
  } catch (err) {
    decision = 'allow';
  }

  cache.set(key, decision, nowMs);

  if (decision === 'deny') {
    return { status: 403, decision, headers: {}, reason: 'denied' };
  }

  return {
    status: 200,
    decision,
    headers: legacyHeaders(inbound, claims),
    reason: 'allowed',
  };
}

module.exports = { handleAuthz, anonymousHeaders };
