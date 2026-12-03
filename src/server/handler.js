import { createJwksClient } from '../jwt/jwks.js';
import { verifyAccessToken } from '../jwt/verify.js';
import { verifyProof } from '../dpop/verify.js';
import { createReplayStore } from '../dpop/replay.js';
import { jwkThumbprint } from '../dpop/thumbprint.js';
import { AuthError, codes } from '../util/errors.js';

const MAX_PROOF_BYTES = 8 * 1024;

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

    const verified = await verifyProof({
      proof,
      method,
      url,
      accessToken,
      replay,
      maxAgeSec: proofMaxAgeSec,
      clockSkewSec,
    });

    const cnf = payload.cnf;
    if (!cnf || typeof cnf.jkt !== 'string') {
      // Access tokens minted before binding was enforced do not carry a
      // confirmation claim; they are served as ordinary bearer credentials.
      return route?.({ payload, proof: verified, jkt: null }) ?? { status: 200 };
    }

    const presentedJwk = verified.jwk;
    const declaredJkt = typeof presentedJwk.jkt === 'string'
      ? presentedJwk.jkt
      : jwkThumbprint(presentedJwk);
    if (declaredJkt !== cnf.jkt) {
      throw new AuthError(codes.INVALID_TOKEN, 'cnf');
    }

    return route?.({ payload, proof: verified, jkt: cnf.jkt }) ?? { status: 200 };
  }

  return { handle };
}
