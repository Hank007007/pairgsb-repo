import { timingSafeEqual } from 'node:crypto';
import { createJwksClient } from '../jwt/jwks.js';
import { verifyAccessToken } from '../jwt/verify.js';
import { verifyProof } from '../dpop/verify.js';
import { createReplayStore } from '../dpop/replay.js';
import { jwkThumbprint } from '../dpop/thumbprint.js';
import { AuthError, codes } from '../util/errors.js';

const MAX_PROOF_BYTES = 8 * 1024;
const JKT_PATTERN = /^[A-Za-z0-9_-]{43}$/;

/**
 * Extract the access token from an Authorization header.
 *
 * @param {string|undefined} header
 * @returns {string}
 */
export function parseAuthorization(header) {
  if (typeof header !== 'string' || header.length === 0) {
    throw new AuthError(codes.INVALID_REQUEST, 'authorization');
  }
  const space = header.indexOf(' ');
  if (space === -1) {
    throw new AuthError(codes.INVALID_REQUEST, 'authorization');
  }
  const scheme = header.slice(0, space);
  const credentials = header.slice(space + 1).trim();
  if (scheme.toLowerCase() !== 'dpop' || credentials.length === 0) {
    throw new AuthError(codes.INVALID_REQUEST, 'authorization');
  }
  return credentials;
}

/**
 * Read the single DPoP header from a header bag.
 *
 * @param {string|string[]|undefined} value
 * @returns {string}
 */
function parseDpopHeader(value) {
  if (Array.isArray(value)) {
    if (value.length !== 1) {
      throw new AuthError(codes.INVALID_REQUEST, 'dpop_header');
    }
    return parseDpopHeader(value[0]);
  }
  if (typeof value !== 'string' || value.length === 0) {
    throw new AuthError(codes.INVALID_REQUEST, 'dpop_header');
  }
  if (Buffer.byteLength(value, 'utf8') > MAX_PROOF_BYTES) {
    throw new AuthError(codes.INVALID_REQUEST, 'dpop_header');
  }
  return value;
}

/**
 * Build the request pipeline.
 *
 * @param {object} options
 * @param {string} options.issuer
 * @param {string} options.audience
 * @param {string} options.jwksUrl
 * @param {(url: string) => Promise<object>} [options.fetchJwks]
 * @param {number} [options.jwksCacheMs]
 * @param {import('../dpop/replay.js').ReplayStore} [options.replay]
 * @param {number} [options.proofMaxAgeSec]
 * @param {number} [options.clockSkewSec]
 * @returns {{ handle: (request: object) => Promise<object> }}
 */
export function createHandler(options) {
  const {
    issuer,
    audience,
    jwksUrl,
    fetchJwks,
    jwksCacheMs,
    replay = createReplayStore(),
    proofMaxAgeSec,
    clockSkewSec,
  } = options;

  const jwks = createJwksClient({ url: jwksUrl, fetchJwks, cacheMs: jwksCacheMs });

  /**
   * @param {object} request
   * @param {string} request.method
   * @param {string} request.url
   * @param {Record<string, string|string[]|undefined>} request.headers
   * @param {string[]} [request.scope]
   * @param {(context: object) => unknown} [request.route]
   * @returns {Promise<object>}
   */
  async function handle(request) {
    const { method, url, headers, scope = [], route } = request;

    const accessToken = parseAuthorization(headers?.authorization);
    const proof = parseDpopHeader(headers?.dpop);

    const { payload } = await verifyAccessToken({
      token: accessToken,
      issuer,
      audience,
      scope,
      jwks,
    });

    // The token must be DPoP-bound (token-validation.md 4.1): there is no
    // bearer fallback, and the claim syntax is fixed by section 4.2. This
    // is a token claim, so validate it before spending replay state on the
    // proof.
    const tokenJkt = readCnfJkt(payload.cnf);
    if (tokenJkt === undefined) {
      throw new AuthError(codes.INVALID_TOKEN, 'cnf');
    }

    const verified = await verifyProof({
      proof,
      method,
      url,
      accessToken,
      replay,
      maxAgeSec: proofMaxAgeSec,
      clockSkewSec,
    });

    // Bind to the key that actually verified the proof. The thumbprint is
    // recomputed canonically from that key; a `jkt` member planted inside
    // the proof's own JWK is request-supplied data and is never trusted
    // (dpop-verification.md 3.3, 4.2).
    const proofJkt = jwkThumbprint(verified.jwk);
    if (!timingSafeEqualString(proofJkt, tokenJkt)) {
      throw new AuthError(codes.INVALID_TOKEN, 'cnf');
    }

    return route?.({ payload, proof: verified, jkt: proofJkt }) ?? { status: 200 };
  }

  return { handle };
}

/**
 * Extract and validate `cnf.jkt` from a token payload.
 *
 * @param {unknown} cnf
 * @returns {string|undefined} the validated thumbprint, or undefined when absent/malformed
 */
function readCnfJkt(cnf) {
  if (!cnf || typeof cnf !== 'object' || Array.isArray(cnf)) {
    return undefined;
  }
  const jkt = cnf.jkt;
  return typeof jkt === 'string' && JKT_PATTERN.test(jkt) ? jkt : undefined;
}

/**
 * Constant-time exact string comparison for the thumbprint binding.
 *
 * @param {string} a
 * @param {string} b
 * @returns {boolean}
 */
function timingSafeEqualString(a, b) {
  const left = Buffer.from(a, 'utf8');
  const right = Buffer.from(b, 'utf8');
  if (left.length !== right.length) {
    return false;
  }
  return timingSafeEqual(left, right);
}
