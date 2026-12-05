import { createPublicKey } from 'node:crypto';
import { AuthError, codes } from '../util/errors.js';

const DEFAULT_CACHE_MS = 10 * 60 * 1000;
const DEFAULT_FORCED_REFRESH_THROTTLE_MS = 1000;

export const ALLOWED_ALGS = Object.freeze([
  'RS256', 'RS384', 'RS512',
  'PS256', 'PS384', 'PS512',
  'ES256', 'ES384', 'ES512',
]);

const EC_CURVES = Object.freeze({
  ES256: 'P-256',
  ES384: 'P-384',
  ES512: 'P-521',
});

/**
 * @param {string} alg
 * @returns {number}
 */
function algStrength(alg) {
  return Number(alg.slice(2));
}

/**
 * @param {string} alg
 * @returns {'rsa'|'ec'}
 */
function algFamily(alg) {
  return alg.startsWith('ES') ? 'ec' : 'rsa';
}

/**
 * Whether a JWK from the key set is allowed to verify signatures at all.
 *
 * @param {object} jwk
 * @returns {boolean}
 */
function isUsableKey(jwk) {
  if (!jwk || typeof jwk !== 'object' || jwk.kty === 'oct') {
    return false;
  }
  if (jwk.use === 'enc') {
    return false;
  }
  if (jwk.kty === 'RSA') {
    return typeof jwk.alg === 'string' && ALLOWED_ALGS.includes(jwk.alg) && algFamily(jwk.alg) === 'rsa';
  }
  if (jwk.kty === 'EC') {
    if (!Object.values(EC_CURVES).includes(jwk.crv)) {
      return false;
    }
    if (jwk.alg !== undefined) {
      return ALLOWED_ALGS.includes(jwk.alg)
        && algFamily(jwk.alg) === 'ec'
        && EC_CURVES[jwk.alg] === jwk.crv;
    }
    return true;
  }
  return false;
}

/**
 * Whether the key could verify a token declaring the given algorithm.
 *
 * @param {object} jwk
 * @param {string} headerAlg
 * @returns {boolean}
 */
function canVerify(jwk, headerAlg) {
  if (!ALLOWED_ALGS.includes(headerAlg)) {
    return false;
  }
  if (jwk.kty === 'EC') {
    return algFamily(headerAlg) === 'ec' && EC_CURVES[headerAlg] === jwk.crv;
  }
  if (jwk.kty === 'RSA' && algFamily(headerAlg) === 'rsa') {
    return typeof jwk.alg !== 'string' || algStrength(jwk.alg) >= algStrength(headerAlg);
  }
  return false;
}

/**
 * Pick the algorithm to verify with, which must not be weaker than the one
 * declared in the token header.
 *
 * @param {object} jwk
 * @param {string} headerAlg
 * @returns {string}
 */
function resolveVerificationAlg(jwk, headerAlg) {
  if (!canVerify(jwk, headerAlg)) {
    throw new AuthError(codes.INVALID_TOKEN, 'alg_key_mismatch');
  }
  if (typeof jwk.alg === 'string' && algStrength(jwk.alg) > algStrength(headerAlg)) {
    return jwk.alg;
  }
  return headerAlg;
}

/**
 * Convert a JWK from the key set into a public key object.
 *
 * @param {object} jwk
 * @returns {import('node:crypto').KeyObject}
 */
export function toPublicKey(jwk) {
  return createPublicKey({ key: jwk, format: 'jwk' });
}

/**
 * Pick the key that should be used for a token with the given header.
 *
 * @param {Array<object>} keys
 * @param {{ kid?: string, alg?: string }} header
 * @returns {object|undefined}
 */
export function selectKey(keys, header) {
  if (header.kid) {
    return keys.find((candidate) => candidate.kid === header.kid);
  }
  if (keys.length === 1) {
    return keys[0];
  }
  const usable = keys.filter((candidate) => canVerify(candidate, header.alg));
  if (usable.length === 1) {
    return usable[0];
  }
  return undefined;
}

/**
 * A cached view of the authorization server's JSON Web Key Set.
 */
export class JwksClient {
  #url;
  #fetchJwks;
  #cacheMs;
  #keys = [];
  #fetchedAt = 0;
  #refreshInFlight = null;
  #lastForcedRefreshAt = 0;

  /**
   * @param {object} options
   * @param {string} options.url
   * @param {(url: string) => Promise<object>} [options.fetchJwks]
   * @param {number} [options.cacheMs]
   */
  constructor({ url, fetchJwks, cacheMs = DEFAULT_CACHE_MS }) {
    if (!url) {
      throw new TypeError('a JWKS url is required');
    }
    this.#url = url;
    this.#cacheMs = cacheMs;
    this.#fetchJwks = fetchJwks ?? defaultFetchJwks;
  }

  /** @returns {number} */
  get fetchedAt() {
    return this.#fetchedAt;
  }

  /** @returns {Array<object>} */
  get keys() {
    return this.#keys;
  }

  #isStale() {
    return this.#fetchedAt === 0 || Date.now() - this.#fetchedAt >= this.#cacheMs;
  }

  /**
   * Fetch the key set and replace the cached copy.
   *
   * Concurrent refreshes share a single request.
   *
   * @returns {Promise<Array<object>>}
   */
  async refresh() {
    if (this.#refreshInFlight) {
      return this.#refreshInFlight;
    }
    this.#refreshInFlight = (async () => {
      try {
        const document = await this.#fetchJwks(this.#url);
        if (!document || !Array.isArray(document.keys)) {
          throw new AuthError(codes.SERVER_ERROR, 'jwks_malformed');
        }
        this.#keys = document.keys.filter(isUsableKey);
        this.#fetchedAt = Date.now();
        return this.#keys;
      } finally {
        this.#refreshInFlight = null;
      }
    })();
    return this.#refreshInFlight;
  }

  /**
   * Return the key and verification algorithm for a token header.
   *
   * @param {{ kid?: string, alg?: string }} header
   * @returns {Promise<{ key: import('node:crypto').KeyObject, jwk: object, alg: string }>}
   */
  async getKey(header) {
    if (this.#isStale()) {
      await this.refresh();
    }
    let jwk = selectKey(this.#keys, header);
    if (!jwk && header.kid) {
      await this.#refreshForUnknownKid();
      jwk = selectKey(this.#keys, header);
    }
    if (!jwk) {
      throw new AuthError(codes.INVALID_TOKEN, 'unknown_key');
    }
    const alg = resolveVerificationAlg(jwk, header.alg);
    return { key: toPublicKey(jwk), jwk, alg };
  }

  /**
   * Refresh because a token named a `kid` the cached set does not have.
   *
   * The retry happens once and is throttled so a flood of unknown kids cannot
   * turn into a flood of JWKS requests. A failure leaves the previous set in
   * place and surfaces as an invalid token, since the key is still unknown.
   *
   * @returns {Promise<void>}
   */
  async #refreshForUnknownKid() {
    if (this.#refreshInFlight) {
      await this.#refreshInFlight;
      return;
    }
    const now = Date.now();
    if (now - this.#lastForcedRefreshAt < DEFAULT_FORCED_REFRESH_THROTTLE_MS) {
      return;
    }
    this.#lastForcedRefreshAt = now;
    try {
      await this.refresh();
    } catch {
      throw new AuthError(codes.INVALID_TOKEN, 'unknown_key');
    }
  }
}

async function defaultFetchJwks(url) {
  const response = await fetch(url, { headers: { accept: 'application/json' } });
  if (!response.ok) {
    throw new AuthError(codes.SERVER_ERROR, `jwks_status_${response.status}`);
  }
  return response.json();
}

/**
 * @param {object} options
 * @returns {JwksClient}
 */
export function createJwksClient(options) {
  return new JwksClient(options);
}
