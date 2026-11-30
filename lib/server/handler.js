'use strict';

const { matchRoute } = require('../route/match');
const { verifyToken, checkAudience, checkScopes } = require('../token/verify');
const { sanitizeInbound, buildIdentityHeaders } = require('../headers/forward');
const { queryUpstream } = require('../decision/upstream');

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
      status: 403,
      decision: 'deny',
      headers: {},
      reason: 'no_route',
    };
  }

  let claims;
  try {
    claims = verifyToken(request.token, policy.keys, { now: nowMs });
  } catch (err) {
    return {
      status: 401,
      decision: 'deny',
      headers: {},
      reason: err.code || 'invalid_token',
    };
  }

  const scopes = String(claims.scope || '').split(' ').filter(Boolean);
  const key = cache.cacheKey({
    sub: claims.sub,
    scopes,
    routeId: route.id,
    method: String(request.method || '').toUpperCase(),
    version: policy.version,
  });

  let localDenyReason = null;
  if (Array.isArray(route.deny) && route.deny.includes(claims.sub)) {
    localDenyReason = 'subject_denied';
  } else if (!checkAudience(claims, route.audience)) {
    localDenyReason = 'audience_mismatch';
  } else if (!checkScopes(claims, route.scopes)) {
    localDenyReason = 'insufficient_scope';
  }
  if (localDenyReason) {
    cache.set(key, 'deny', nowMs);
    return { status: 403, decision: 'deny', headers: {}, reason: localDenyReason };
  }

  const cached = cache.get(key, nowMs);
  if (cached) {
    if (cached === 'allow') {
      return {
        status: 200,
        decision: 'allow',
        headers: { ...inbound, ...buildIdentityHeaders(claims, route) },
        reason: 'cached',
      };
    }
    return { status: 403, decision: 'deny', headers: {}, reason: 'cached' };
  }

  let decision;
  try {
    const upstreamSaid = await queryUpstream(authorizer, { ...request, route, claims }, timeoutMs);
    decision = upstreamSaid ? 'allow' : 'deny';
  } catch (err) {
    return { status: 503, decision: 'error', headers: {}, reason: 'upstream_unavailable' };
  }

  cache.set(key, decision, nowMs);

  if (decision === 'deny') {
    return { status: 403, decision, headers: {}, reason: 'denied' };
  }

  return {
    status: 200,
    decision,
    headers: { ...inbound, ...buildIdentityHeaders(claims, route) },
    reason: 'allowed',
  };
}

module.exports = { handleAuthz };
