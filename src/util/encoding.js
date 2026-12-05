import { createHash } from 'node:crypto';

/**
 * Encode a buffer as base64url without padding.
 *
 * @param {Buffer|Uint8Array|string} value
 * @returns {string}
 */
export function base64url(value) {
  const buf = Buffer.isBuffer(value) ? value : Buffer.from(value);
  return buf.toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

/**
 * Decode a base64url string without padding.
 *
 * @param {string} value
 * @returns {Buffer}
 */
export function fromBase64url(value) {
  const padded = value.replace(/-/g, '+').replace(/_/g, '/');
  const pad = padded.length % 4 === 0 ? '' : '='.repeat(4 - (padded.length % 4));
  return Buffer.from(padded + pad, 'base64');
}

/**
 * Decode a JWT into its parts without verifying anything.
 *
 * @param {string} token
 * @returns {{ header: object, payload: object, signingInput: string, signature: Buffer }}
 */
export function decodeJwt(token) {
  if (typeof token !== 'string') {
    throw new TypeError('token must be a string');
  }
  const parts = token.split('.');
  if (parts.length !== 3) {
    throw new Error('malformed_jwt');
  }
  const [encodedHeader, encodedPayload, encodedSignature] = parts;
  let header;
  let payload;
  try {
    header = JSON.parse(fromBase64url(encodedHeader).toString('utf8'));
    payload = JSON.parse(fromBase64url(encodedPayload).toString('utf8'));
  } catch {
    throw new Error('malformed_jwt');
  }
  if (header === null || typeof header !== 'object' || Array.isArray(header)) {
    throw new Error('malformed_jwt');
  }
  if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) {
    throw new Error('malformed_jwt');
  }
  return {
    header,
    payload,
    signingInput: `${encodedHeader}.${encodedPayload}`,
    signature: fromBase64url(encodedSignature),
  };
}

/**
 * SHA-256 digest of a UTF-8 string, as a Buffer.
 *
 * @param {string} value
 * @returns {Buffer}
 */
export function sha256(value) {
  return createHash('sha256').update(value, 'utf8').digest();
}

const UNRESERVED = /[A-Za-z0-9\-._~]/;
const DEFAULT_PORTS = { http: '80', https: '443' };

/**
 * Percent-decode every escape that names an unreserved character.
 *
 * @param {string} path
 * @returns {string}
 */
function decodeUnreserved(path) {
  return path.replace(/%([0-9A-Fa-f]{2})/g, (match, hex) => {
    const char = String.fromCharCode(parseInt(hex, 16));
    return UNRESERVED.test(char) ? char : match.toUpperCase();
  });
}

/**
 * Remove `.` and `..` dot segments from a path (RFC 3986 section 5.2.4).
 *
 * @param {string} path
 * @returns {string}
 */
function removeDotSegments(path) {
  const output = [];
  let input = path;
  while (input.length > 0) {
    if (input.startsWith('../')) {
      input = input.slice(3);
    } else if (input.startsWith('./')) {
      input = input.slice(2);
    } else if (input.startsWith('/./')) {
      input = `/${input.slice(3)}`;
    } else if (input === '/.') {
      input = '/';
    } else if (input.startsWith('/../')) {
      input = `/${input.slice(4)}`;
      output.pop();
    } else if (input === '/..') {
      input = '/';
      output.pop();
    } else if (input === '.' || input === '..') {
      input = '';
    } else {
      const slash = input.indexOf('/', input.startsWith('/') ? 1 : 0);
      const segment = slash === -1 ? input : input.slice(0, slash);
      output.push(segment);
      input = slash === -1 ? '' : input.slice(slash);
    }
  }
  return output.join('');
}

/**
 * Normalize an HTTP URI for exact comparison.
 *
 * The scheme and host are lowercased, default ports are dropped, the path has
 * unreserved percent-escapes decoded and dot segments removed, and the query is
 * kept verbatim (an empty query counts as absent). See dpop-verification.md
 * section 2.3.
 *
 * @param {string} uri
 * @returns {{ scheme: string, host: string, port: string|null, path: string, query: string }}
 */
export function normalizeHttpUri(uri) {
  if (typeof uri !== 'string') {
    throw new TypeError('uri must be a string');
  }
  const match = /^([A-Za-z][A-Za-z0-9+.-]*):\/\/([^/?#]*)([^?#]*)(?:\?([^#]*))?$/.exec(uri);
  if (!match) {
    throw new Error('malformed_uri');
  }
  const [, rawScheme, authority, rawPath, rawQuery] = match;
  const scheme = rawScheme.toLowerCase();

  let host = authority;
  let port = null;
  const lastColon = authority.lastIndexOf(':');
  if (lastColon !== -1 && !authority.slice(lastColon).includes(']')) {
    host = authority.slice(0, lastColon);
    port = authority.slice(lastColon + 1);
  }
  host = host.toLowerCase();
  if (port !== null && DEFAULT_PORTS[scheme] === port) {
    port = null;
  }

  const path = removeDotSegments(decodeUnreserved(rawPath.length > 0 ? rawPath : '/'));
  const query = rawQuery === undefined || rawQuery.length === 0 ? '' : rawQuery;

  return { scheme, host, port, path, query };
}

/**
 * Report whether two HTTP URIs are equal after normalization.
 *
 * @param {string} presented
 * @param {string} expected
 * @returns {boolean}
 */
export function sameHttpUri(presented, expected) {
  let left;
  let right;
  try {
    left = normalizeHttpUri(presented);
    right = normalizeHttpUri(expected);
  } catch {
    return false;
  }
  return left.scheme === right.scheme
    && left.host === right.host
    && left.port === right.port
    && left.path === right.path
    && left.query === right.query;
}
