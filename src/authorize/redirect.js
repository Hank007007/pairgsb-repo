// Redirect URI matching.
//
// Every comparison here decides whether the server may send a user agent to a
// client-controlled location, so it is a security boundary. The rules are in
// docs/redirect-uri.md. Registered URIs are exact strings; registrations never
// contain patterns.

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

const LOOPBACK_HOSTS = new Set(['127.0.0.1', 'localhost', '[::1]', '::1']);

/**
 * @param {URL} url
 * @returns {boolean}
 */
export function isLoopback(url) {
  return url.protocol === 'http:' && LOOPBACK_HOSTS.has(url.hostname);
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

  for (const registered of registeredUris) {
    if (typeof registered !== 'string') {
      continue;
    }
    const known = parseUri(registered);
    if (!known) {
      continue;
    }

    if (candidate === registered) {
      return true;
    }

    if (candidate.startsWith(registered)) {
      return true;
    }

    if (
      isLoopback(known) &&
      isLoopback(target) &&
      known.pathname === target.pathname &&
      known.search === target.search
    ) {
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
