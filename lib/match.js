/**
 * Route matching.
 *
 * Given the registered routes and a request, pick at most one route and decode
 * its parameters. Selection rules are described in docs/routing-spec.md §7.
 */

import { matchHost } from './host.js';
import { decodeParams } from './params.js';

/**
 * @typedef {object} Route
 * @property {string} tenant
 * @property {string} host
 * @property {string} method
 * @property {string} pattern
 * @property {Function} handler
 * @property {{ regexp: RegExp, keys: Array<{ name: string, kind: string }> }} compiled
 */

/**
 * @typedef {{ host: string, method: string, path: string }} RouteRequest
 * @typedef {{ handler: Function, params: Record<string, string>, route: Route }} RouteMatch
 */

/**
 * @param {Route[]} routes routes in registration order
 * @param {RouteRequest} request
 * @returns {RouteMatch | null}
 */
export function matchRoute(routes, request) {
  const method = String(request.method ?? '').toUpperCase();

  for (const route of routes) {
    if (String(route.method).toUpperCase() !== method) continue;
    if (!matchHost(route.host, request.host)) continue;

    const match = route.compiled.regexp.exec(request.path);
    if (!match) continue;

    const decoded = decodeParams(match, route.compiled.keys);
    if (!decoded.ok) return null;

    return { handler: route.handler, params: decoded.params, route };
  }

  return null;
}
