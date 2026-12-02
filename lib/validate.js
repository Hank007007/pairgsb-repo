/**
 * Pattern validation.
 *
 * Structural rules are described in docs/routing-spec.md §3.3. Validation
 * answers one question: may this string be registered as a path pattern at
 * all? It does not attempt to match paths.
 */

const NAME = /^[A-Za-z_][A-Za-z0-9_]*$/;

/**
 * @param {unknown} pattern
 * @returns {boolean} true when the pattern is structurally valid.
 */
export function validatePattern(pattern) {
  if (typeof pattern !== 'string' || pattern.length === 0) return false;
  if (!pattern.startsWith('/')) return false;
  if (pattern.includes('?') || pattern.includes('#')) return false;

  const segments = pattern.split('/').slice(1);
  const names = new Set();

  for (let i = 0; i < segments.length; i += 1) {
    const segment = segments[i];
    const isLast = i === segments.length - 1;

    if (segment === '') {
      // Only a trailing slash may produce an empty segment.
      if (!isLast) return false;
      continue;
    }

    if (segment.startsWith(':')) {
      const name = segment.slice(1);
      if (!NAME.test(name)) return false;
      if (names.has(name)) return false;
      names.add(name);
      continue;
    }

    if (segment.startsWith('*')) {
      const name = segment.slice(1);
      if (!NAME.test(name)) return false;
      if (!isLast) return false;
      if (names.has(name)) return false;
      names.add(name);
    }
  }

  return true;
}
