'use strict';

/**
 * Normalise a request method for comparison. The wildcard entry keeps its
 * literal spelling.
 */
function normalizeMethod(method) {
  if (method === undefined || method === null || method === '*') return '*';
  return String(method).toUpperCase();
}

/**
 * Produce the path form used for matching: no query string, no duplicated
 * slashes, a leading slash, and no trailing slash (except for the root).
 */
function normalizePath(raw) {
  let value = String(raw === undefined || raw === null ? '/' : raw);
  const query = value.indexOf('?');
  if (query !== -1) value = value.slice(0, query);
  const fragment = value.indexOf('#');
  if (fragment !== -1) value = value.slice(0, fragment);
  value = value.replace(/\/{2,}/g, '/');
  if (!value.startsWith('/')) value = `/${value}`;
  if (value.length > 1) value = value.replace(/\/+$/, '');
  return value || '/';
}

/**
 * Turn a policy route definition into the shape used by the matcher. The
 * compiled form records how many path segments the prefix spans and the
 * boundary that separates it from the next segment.
 */
function compileRoute(route) {
  const prefix = normalizePath(route.prefix);
  const segments = prefix === '/' ? 1 : prefix.split('/').filter(Boolean).length;
  return {
    ...route,
    prefix,
    method: normalizeMethod(route.method),
    segments,
    boundary: prefix === '/' ? '/' : `${prefix}/`,
  };
}

/**
 * Select the route for a request.
 *
 * @param {Array<object>} routes compiled route definitions
 * @param {string} path request path
 * @param {string} method request method
 * @returns {object|null} the selected route, or null when none applies
 */
function matchRoute(routes, path, method) {
  const normalized = normalizePath(path);
  const requestMethod = normalizeMethod(method);
  const candidates = [];
  for (const route of routes || []) {
    const compiled = route.segments === undefined ? compileRoute(route) : route;
    const atBoundary =
      normalized === compiled.prefix || normalized.startsWith(compiled.boundary);
    if (!atBoundary) continue;
    const methodMatches =
      compiled.method === '*' || compiled.method === requestMethod;
    if (!methodMatches) continue;
    candidates.push(compiled);
  }
  if (candidates.length === 0) return null;
  candidates.sort((left, right) => {
    if (right.segments !== left.segments) return right.segments - left.segments;
    const leftRank = left.method === '*' ? 0 : 1;
    const rightRank = right.method === '*' ? 0 : 1;
    return rightRank - leftRank;
  });
  return candidates[0];
}

module.exports = {
  normalizeMethod,
  normalizePath,
  compileRoute,
  matchRoute,
};
