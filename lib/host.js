/**
 * Host pattern matching.
 *
 * Host patterns are compared against the host of an incoming request. Case,
 * ports and wildcard labels are described in docs/routing-spec.md §5.
 */

/**
 * @param {string} pattern registered host pattern
 * @param {string} host request host, possibly including a port
 * @returns {boolean}
 */
export function matchHost(pattern, host) {
  if (typeof pattern !== 'string' || typeof host !== 'string') return false;
  if (pattern.length === 0 || host.length === 0) return false;
  return host.endsWith(pattern);
}
