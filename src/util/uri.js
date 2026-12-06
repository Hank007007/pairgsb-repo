/**
 * Exact HTTP URI comparison for DPoP `htu` (dpop-verification.md 2.3).
 *
 * Both the proof's `htu` and the request URI are normalized with the same
 * procedure and compared byte-exactly afterwards. There is deliberately no
 * prefix/substring matching and no query normalization.
 */

const DEFAULT_PORTS = Object.freeze({ http: '80', https: '443' });
const UNRESERVED = /^[A-Za-z0-9\-._~]$/;
const PERCENT_ESCAPE = /%([0-9A-Fa-f]{2})/g;

/**
 * Percent-decode escapes that name unreserved characters (RFC 3986 section
 * 2.3). Other escapes are preserved, with their hex digits upper-cased so
 * equivalent encodings compare equal.
 *
 * @param {string} path
 * @returns {string}
 */
function decodeUnreserved(path) {
  return path.replace(PERCENT_ESCAPE, (match, hex) => {
    const decoded = String.fromCharCode(Number.parseInt(hex, 16));
    return UNRESERVED.test(decoded) ? decoded : `%${hex.toUpperCase()}`;
  });
}

/**
 * Remove `.` and `..` dot segments from an absolute or relative path using
 * the RFC 3986 section 5.2.4 algorithm.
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
      const searchFrom = input.startsWith('/') ? 1 : 0;
      const slash = input.indexOf('/', searchFrom);
      const segment = slash === -1 ? input : input.slice(0, slash);
      output.push(segment);
      input = slash === -1 ? '' : input.slice(slash);
    }
  }
  return output.join('');
}

/**
 * Normalize an HTTP(S) URI into comparable components.
 *
 * @param {string} uri
 * @returns {{ scheme: string, host: string, port: string|null, path: string, query: string }}
 * @throws {Error} when the value is not an absolute HTTP(S)-style URI
 */
export function normalizeHttpUri(uri) {
  if (typeof uri !== 'string' || uri.length === 0) {
    throw new Error('malformed_uri');
  }
  const schemeMatch = /^([A-Za-z][A-Za-z0-9+.-]*):/.exec(uri);
  if (!schemeMatch) {
    throw new Error('malformed_uri');
  }
  const scheme = schemeMatch[1].toLowerCase();
  let remainder = uri.slice(schemeMatch[0].length);
  if (!remainder.startsWith('//')) {
    throw new Error('malformed_uri');
  }
  remainder = remainder.slice(2);

  const fragmentIndex = remainder.indexOf('#');
  if (fragmentIndex !== -1) {
    remainder = remainder.slice(0, fragmentIndex);
  }

  let rawQuery = null;
  const queryIndex = remainder.indexOf('?');
  if (queryIndex !== -1) {
    rawQuery = remainder.slice(queryIndex + 1);
    remainder = remainder.slice(0, queryIndex);
  }

  const pathSlash = remainder.indexOf('/');
  let authority;
  let rawPath;
  if (pathSlash === -1) {
    authority = remainder;
    rawPath = '';
  } else {
    authority = remainder.slice(0, pathSlash);
    rawPath = remainder.slice(pathSlash);
  }
  if (!authority) {
    throw new Error('malformed_uri');
  }

  let hostPort = authority;
  const userInfoAt = authority.lastIndexOf('@');
  if (userInfoAt !== -1) {
    hostPort = authority.slice(userInfoAt + 1);
  }

  let host;
  let port = null;
  if (hostPort.startsWith('[')) {
    const bracketClose = hostPort.indexOf(']');
    if (bracketClose === -1) {
      throw new Error('malformed_uri');
    }
    host = hostPort.slice(0, bracketClose + 1);
    const afterBracket = hostPort.slice(bracketClose + 1);
    if (afterBracket !== '') {
      if (!afterBracket.startsWith(':')) {
        throw new Error('malformed_uri');
      }
      port = afterBracket.slice(1);
    }
  } else {
    const colon = hostPort.lastIndexOf(':');
    if (colon !== -1) {
      host = hostPort.slice(0, colon);
      port = hostPort.slice(colon + 1);
    } else {
      host = hostPort;
    }
  }

  host = host.toLowerCase();
  if (port !== null) {
    if (!/^\d+$/.test(port)) {
      throw new Error('malformed_uri');
    }
    const numericPort = Number(port);
    if (DEFAULT_PORTS[scheme] !== undefined && numericPort === Number(DEFAULT_PORTS[scheme])) {
      port = null;
    } else {
      port = String(numericPort);
    }
  }

  const normalizedPath = removeDotSegments(decodeUnreserved(rawPath.length > 0 ? rawPath : '/'));
  const query = rawQuery === null || rawQuery.length === 0 ? '' : rawQuery;

  return { scheme, host, port, path: normalizedPath, query };
}

/**
 * Exact equality of two URIs after the shared normalization.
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
