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
 * Applies the two escape sequences defined by the format.
 */
export function decodeSegment(token) {
  return token.replace(/~0/g, '~').replace(/~1/g, '/');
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
  return tokens.map((token) => decodeSegment(token));
}

/**
 * Interpret a decoded segment as an array index.
 *
 * Returns the numeric index. Throws a `PointerError` for values that do not
 * denote a position in an array.
 */
export function segmentToIndex(segment) {
  const asNumber = Number(segment);
  if (!Number.isInteger(asNumber) || asNumber < 0) {
    throw new PointerError(`array index is not a valid integer: "${segment}"`, { token: segment });
  }
  return asNumber;
}
