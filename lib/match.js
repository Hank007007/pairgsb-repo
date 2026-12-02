/**
 * Route matching.
 *
 * Given the registered routes and a request, pick at most one route and decode
 * its parameters. Selection rules are described in docs/routing-spec.md §7.
 */

import { matchHost } from './host.js';
import { decodeParams, validateRequestPath } from './params.js';

/**
 * @typedef {object} Route
 * @property {string} tenant
 * @property {string} host
 * @property {string} method
 * @property {string} pattern
 * @property {Function} handler
 * @property {{ regexp: RegExp, keys: Array<{ name: string, kind: string }>, segments: Array<object> }} compiled
 */

/**
 * @typedef {{ host: string, method: string, path: string }} RouteRequest
 * @typedef {{ handler: Function, params: Record<string, string>, route: Route }} RouteMatch
 */

const KIND_RANK = Object.freeze({
  literal: 0,
  param: 1,
  wildcard: 2,
});

/**
 * @param {Array<object>} segments
 * @returns {number}
 */
function rankOf(segment) {
  return KIND_RANK[segment.kind] ?? KIND_RANK.literal;
}

/**
 * Return the pattern's segment kinds, falling back to reading the pattern when
 * a route was assembled without compiled metadata.
 *
 * @param {Route} route
 * @returns {Array<object>}
 */
function segmentsOf(route) {
  if (route.compiled && Array.isArray(route.compiled.segments)) {
    return route.compiled.segments;
  }

  const pattern = String(route.pattern ?? '');
  return pattern.split('/').slice(1).map((segment) => {
    if (segment.startsWith(':') && segment.length > 1) {
      return { kind: 'param', name: segment.slice(1) };
    }
    if (segment.startsWith('*') && segment.length > 1) {
      return { kind: 'wildcard', name: segment.slice(1) };
    }
    return { kind: 'literal', value: segment };
  });
}

/**
 * Compare candidates by specificity, left to right. A negative value means
 * `a` wins. Registration order (`order`) only breaks an otherwise exact tie.
 *
 * @param {{ segments: Array<object>, order: number }} a
 * @param {{ segments: Array<object>, order: number }} b
 * @returns {number}
 */
function compareCandidates(a, b) {
  const common = Math.min(a.segments.length, b.segments.length);

  for (let i = 0; i < common; i += 1) {
    const rankA = rankOf(a.segments[i]);
    const rankB = rankOf(b.segments[i]);
    if (rankA !== rankB) return rankA - rankB;
  }

  if (a.segments.length === b.segments.length) {
    return a.order - b.order;
  }

  if (a.segments.length < b.segments.length) {
    const next = b.segments[a.segments.length];
    return rankOf(next) === KIND_RANK.wildcard ? -1 : 1;
  }

  const next = a.segments[b.segments.length];
  return rankOf(next) === KIND_RANK.wildcard ? 1 : -1;
}

/**
 * @param {Route[]} routes routes in registration order
 * @param {RouteRequest} request
 * @returns {RouteMatch | null}
 */
export function matchRoute(routes, request) {
  if (!request || typeof request !== 'object') return null;
  if (!validateRequestPath(request.path)) return null;

  const method = String(request.method ?? '').toUpperCase();
  let best = null;

  for (let order = 0; order < routes.length; order += 1) {
    const route = routes[order];
    if (String(route.method).toUpperCase() !== method) continue;
    if (!matchHost(route.host, request.host)) continue;

    const match = route.compiled.regexp.exec(request.path);
    if (!match) continue;

    const candidate = { route, match, segments: segmentsOf(route), order };
    if (best === null || compareCandidates(candidate, best) < 0) {
      best = candidate;
    }
  }

  if (best === null) return null;

  const decoded = decodeParams(best.match, best.route.compiled.keys);
  if (!decoded.ok) return null;

  return {
    handler: best.route.handler,
    params: decoded.params,
    route: best.route,
  };
}
