/**
 * Parameter decoding.
 *
 * Captured path segments are percent-decoded and returned as route parameters.
 * The rules are described in docs/routing-spec.md §4.
 */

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
        const segments = raw.split('/').map((segment) => decodeURIComponent(decodeURIComponent(segment)));
        params[key.name] = segments.join('/');
      } else {
        params[key.name] = decodeURIComponent(decodeURIComponent(raw));
      }
    }
  } catch {
    return { ok: false, params: null };
  }

  return { ok: true, params };
}
