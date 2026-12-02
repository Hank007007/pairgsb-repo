/**
 * Host pattern matching.
 *
 * Host patterns are compared against the host of an incoming request. Case,
 * ports and wildcard labels are described in docs/routing-spec.md §5.
 */

/**
 * Normalise a request host: trim whitespace, remove a trailing port (including
 * bracketed IPv6 forms) and lowercase for case-insensitive comparison.
 *
 * @param {string} host
 * @returns {string}
 */
function normaliseRequestHost(host) {
  let value = host.trim();

  if (value.startsWith('[')) {
    const close = value.indexOf(']');
    if (close !== -1) {
      const suffix = value.slice(close + 1);
      if (suffix === '' || /^:\d+$/.test(suffix)) {
        value = value.slice(0, close + 1);
      }
    }
  } else {
    const withPort = value.match(/^([^:]+):(\d+)$/);
    if (withPort) value = withPort[1];
  }

  return value.toLowerCase();
}

/**
 * @param {string} pattern registered host pattern
 * @param {string} host request host, possibly including a port
 * @returns {boolean}
 */
export function matchHost(pattern, host) {
  if (typeof pattern !== 'string' || typeof host !== 'string') return false;

  const normalisedPattern = pattern.trim().toLowerCase();
  const normalisedHost = normaliseRequestHost(host);

  if (normalisedPattern.length === 0 || normalisedHost.length === 0) return false;
  if (normalisedPattern === '*') return true;

  if (normalisedPattern.startsWith('*.')) {
    const suffix = normalisedPattern.slice(1);
    if (!normalisedHost.endsWith(suffix)) return false;

    const prefix = normalisedHost.slice(0, normalisedHost.length - suffix.length);
    return prefix.length > 0 && !prefix.endsWith('.');
  }

  return normalisedHost === normalisedPattern;
}
