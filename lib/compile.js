/**
 * Path pattern compilation.
 *
 * Turns a registered pattern into a regular expression plus the ordered list
 * of capture keys. The grammar is described in docs/routing-spec.md §3.
 */

/**
 * @typedef {{ name: string, kind: 'param' | 'wildcard' }} CaptureKey
 * @typedef {{ kind: 'literal', value: string } | { kind: 'param' | 'wildcard', name: string }} Segment
 * @typedef {{ regexp: RegExp, keys: CaptureKey[], segments: Segment[] }} CompiledPattern
 */

const REGEXP_SPECIALS = /[.*+?^${}()|[\]\\]/g;

/**
 * Escape text so it is matched literally by a regular expression.
 *
 * @param {string} value
 * @returns {string}
 */
function escapeLiteral(value) {
  return value.replace(REGEXP_SPECIALS, '\\$&');
}

/**
 * @param {string} pattern
 * @returns {CompiledPattern}
 */
export function compilePattern(pattern) {
  const segments = pattern.split('/').slice(1);
  const keys = [];
  const parts = [];
  let source = '^';

  for (const segment of segments) {
    if (segment.startsWith(':')) {
      const name = segment.slice(1);
      keys.push({ name, kind: 'param' });
      parts.push({ kind: 'param', name });
      source += '/([^/]+)';
    } else if (segment.startsWith('*')) {
      const name = segment.slice(1);
      keys.push({ name, kind: 'wildcard' });
      parts.push({ kind: 'wildcard', name });
      source += '/(.*)';
    } else {
      parts.push({ kind: 'literal', value: segment });
      source += `/${escapeLiteral(segment)}`;
    }
  }

  source += '$';
  return { regexp: new RegExp(source), keys, segments: parts };
}
