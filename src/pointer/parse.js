/**
 * JSON Pointer parsing utilities.
 *
 * See docs/pointer-rfc.md for the rules this module is expected to follow.
 */

/**
 * Raised when a pointer (or one of its tokens) cannot be interpreted.
 */
export class PointerError extends Error {
  constructor(message, { pointer, token } = {}) {
    super(message);
    this.name = 'PointerError';
    if (pointer !== undefined) this.pointer = pointer;
    if (token !== undefined) this.token = token;
  }
}

/**
 * Decode a single reference token into its segment text.
 *
 * Applies the two escape sequences defined by the format in a single
 * left-to-right scan (§2.2): `~1` becomes `/` and `~0` becomes `~`.
 * Because each tilde is consumed exactly once, `~01` decodes to the literal
 * text `~1` rather than `/`. Any tilde not followed by `0` or `1`
 * (including `~~`, a trailing `~`, or `~2`) is a syntax error (§2.1).
 */
export function decodeSegment(token) {
  let result = '';
  for (let i = 0; i < token.length; i += 1) {
    const char = token[i];
    if (char !== '~') {
      result += char;
      continue;
    }
    const next = token[i + 1];
    if (next === '1') {
      result += '/';
    } else if (next === '0') {
      result += '~';
    } else {
      throw new PointerError(
        `invalid escape sequence in reference token: "${token}"`,
        { token },
      );
    }
    i += 1;
  }
  return result;
}

/**
 * Parse a JSON Pointer into its decoded segments.
 *
 * Returns an array of strings. The empty pointer yields `[]` (the document
 * root). A pointer with a trailing slash yields a trailing empty segment.
 */
export function parsePointer(pointer) {
  if (typeof pointer !== 'string') {
    throw new PointerError('pointer must be a string', { pointer });
  }
  if (pointer === '') {
    return [];
  }
  if (!pointer.startsWith('/')) {
    throw new PointerError('pointer must start with "/"', { pointer });
  }

  const tokens = pointer.split('/').slice(1);
  try {
    return tokens.map((token) => decodeSegment(token));
  } catch (error) {
    if (error instanceof PointerError) {
      throw new PointerError(error.message, { pointer, token: error.token });
    }
    throw error;
  }
}

/**
 * Interpret a decoded segment as an array index.
 *
 * Returns the numeric index. Throws a `PointerError` for values that do not
 * denote a position in an array (§3.1): only canonical decimal digit strings
 * are accepted (the sole `0` carries no leading zero), and the value must fit
 * in the safe integer range. The append marker `-` is not an index and is
 * rejected here; callers implementing `add` handle it separately.
 */
export function segmentToIndex(segment) {
  if (typeof segment !== 'string' || !/^(0|[1-9][0-9]*)$/.test(segment)) {
    throw new PointerError(`array index is not a valid integer: "${segment}"`, { token: segment });
  }
  const index = Number(segment);
  if (!Number.isSafeInteger(index)) {
    throw new PointerError(
      `array index is outside the safe integer range: "${segment}"`,
      { token: segment },
    );
  }
  return index;
}
