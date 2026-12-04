// Redirect URI matching.
//
// Every comparison here decides whether the server may send a user agent to a
// client-controlled location, so it is a security boundary. The rules are in
// docs/redirect-uri.md.

/**
 * Parse a URI string, returning undefined when it is not a valid absolute URI.
 *
 * @param {string} value
 * @returns {URL|undefined}
 */
export function parseUri(value) {
  if (typeof value !== 'string' || value.length === 0) {
    return undefined;
  }
  try {
    return new URL(value);
  } catch {
    return undefined;
  }
}

const LOOPBACK_HOSTS = new Set(['127.0.0.1', '[::1]', '::1']);

/**
 * @param {URL} url
 * @returns {boolean}
 */
export function isLoopback(url) {
  return url.protocol === 'http:' && LOOPBACK_HOSTS.has(url.hostname);
}

/**
 * The narrow loopback port exception of docs/redirect-uri.md 搂2.3: the
 * registered URI must be http on a loopback literal without a port, and the
 * request must keep the scheme, host, path, and query, differing only in
 * port.
 *
 * @param {URL} known  parsed registered URI
 * @param {URL} target  parsed request URI
 * @returns {boolean}
 */
function loopbackPortException(known, target) {
  if (!isLoopback(known) || !isLoopback(target)) {
    return false;
  }
  if (known.port !== '') {
    return false;
  }
  return known.hostname === target.hostname
    && known.pathname === target.pathname
    && known.search === target.search;
}

/**
 * Decide whether a submitted redirect_uri is acceptable for a client.
 *
 * @param {readonly string[]} registeredUris
 * @param {string} candidate
 * @returns {boolean}
 */
export function matches(registeredUris, candidate) {
  if (!Array.isArray(registeredUris) && !(registeredUris instanceof Set)) {
    return false;
  }
  const target = parseUri(candidate);
  if (!target) {
    return false;
  }
  if (target.hash !== '') {
    return false;
  }

  for (const registered of registeredUris) {
    if (typeof registered !== 'string') {
      continue;
    }
    if (candidate === registered) {
      return true;
    }
    const known = parseUri(registered);
    if (!known) {
      continue;
    }
    if (loopbackPortException(known, target)) {
      return true;
    }
  }

  return false;
}

/**
 * Return the submitted URI when it is acceptable for the client.
 *
 * @param {readonly string[]} registeredUris
 * @param {string} candidate
 * @returns {string|undefined}
 */
export function matchRedirectUri(registeredUris, candidate) {
  return matches(registeredUris, candidate) ? candidate : undefined;
}
