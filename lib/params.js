/**
 * Parameter decoding.
 *
 * Captured path segments are percent-decoded and returned as route parameters.
 * The rules are described in docs/routing-spec.md §4.
 */

/**
 * Decode one segment exactly once and reject dot segments.
 *
 * @param {string} segment
 * @returns {string}
 */
function decodeSegment(segment) {
  const value = decodeURIComponent(segment);
  if (value === '.' || value === '..') {
    throw new URIError('dot segment');
  }
  return value;
}

/**
 * Check whether the whole request path is acceptable under the decoding rules.
 * A malformed escape or a dot segment anywhere invalidates the request for
 * every route.
 *
 * @param {unknown} path
 * @returns {boolean}
 */
export function validateRequestPath(path) {
  if (typeof path !== 'string') return false;

  try {
    for (const segment of path.split('/')) {
      decodeSegment(segment);
    }
  } catch {
    return false;
  }

  return true;
}

/**
 * @param {RegExpExecArray} match result of executing a compiled pattern
 * @param {Array<{ name: string, kind: 'param' | 'wildcard' }>} keys captures
 * @returns {{ ok: true, params: Record<string, string> } | { ok: false, params: null }}
 */
export function decodeParams(match, keys) {
  const params = Object.create(null);

  try {
    for (let i = 0; i < keys.length; i += 1) {
      const key = keys[i];
      const raw = match[i + 1] ?? '';

      if (key.kind === 'wildcard') {
        const segments = raw.split('/').map((segment) => decodeSegment(segment));
        params[key.name] = segments.join('/');
      } else {
        params[key.name] = decodeSegment(raw);
      }
    }
  } catch {
    return { ok: false, params: null };
  }

  return { ok: true, params };
}
