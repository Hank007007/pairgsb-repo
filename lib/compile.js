/**
 * Path pattern compilation.
 *
 * Turns a registered pattern into a regular expression plus the ordered list
 * of capture keys. The grammar is described in docs/routing-spec.md §3.
 */

/**
 * @typedef {{ name: string, kind: 'param' | 'wildcard' }} CaptureKey
 * @typedef {{ regexp: RegExp, keys: CaptureKey[] }} CompiledPattern
 */

/**
 * @param {string} pattern
 * @returns {CompiledPattern}
 */
export function compilePattern(pattern) {
  const segments = pattern.split('/').slice(1);
  const keys = [];
  let source = '^';

  for (const segment of segments) {
    if (segment.startsWith(':')) {
      keys.push({ name: segment.slice(1), kind: 'param' });
      source += '/(.+)';
    } else if (segment.startsWith('*')) {
      keys.push({ name: segment.slice(1), kind: 'wildcard' });
      source += '/(.*)';
    } else {
      source += `/${segment}`;
    }
  }

  source += '$';
  return { regexp: new RegExp(source), keys };
}
