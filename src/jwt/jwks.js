import { createPublicKey } from 'node:crypto';
import { AuthError, codes } from '../util/errors.js';
import {
  ALLOWED_ALGS,
  isUsableSigningKey,
  jwkCanVerifyAlg,
  resolveVerificationAlg,
} from '../util/algorithms.js';

const DEFAULT_CACHE_MS = 10 * 60 * 1000;
const DEFAULT_FORCED_REFRESH_THROTTLE_MS = 1000;

export { ALLOWED_ALGS };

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
  if (header && header.kid) {
    return keys.find((candidate) => candidate.kid === header.kid);
  }
  // Without a kid the token must be tied to exactly one usable key
  // (token-validation.md 2.1). Never fall back to the first key in the set.
  if (keys.length === 1) {
    return keys[0];
  }
  const usable = keys.filter((candidate) => jwkCanVerifyAlg(candidate, header?.alg));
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
  #forcedRefreshThrottleMs;

  /**
   * @param {object} options
   * @param {string} options.url
   * @param {(url: string) => Promise<object>} [options.fetchJwks]
   * @param {number} [options.cacheMs]
   * @param {number} [options.forcedRefreshThrottleMs]
   */
  constructor({
    url,
    fetchJwks,
    cacheMs = DEFAULT_CACHE_MS,
    forcedRefreshThrottleMs = DEFAULT_FORCED_REFRESH_THROTTLE_MS,
  }) {
    if (!url) {
      throw new TypeError('a JWKS url is required');
    }
    this.#url = url;
    this.#cacheMs = cacheMs;
    this.#fetchJwks = fetchJwks ?? defaultFetchJwks;
    this.#forcedRefreshThrottleMs = forcedRefreshThrottleMs;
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
        // The snapshot is replaced atomically by a single assignment, and
        // unusable keys (enc-only, symmetric, unsupported alg/curve) are
        // dropped before it becomes visible.
        this.#keys = document.keys.filter(isUsableSigningKey);
        this.#fetchedAt = Date.now();
        return this.#keys;
      } catch (error) {
        // A failed fetch must not leave a partial snapshot or leak a raw
        // transport error; the previous set (if any) stays in place because
        // the assignment above never ran.
        if (error instanceof AuthError) {
          throw error;
        }
        throw new AuthError(codes.SERVER_ERROR, 'jwks_fetch_failed');
      } finally {
        this.#refreshInFlight = null;
      }
    })();
    return this.#refreshInFlight;
  }

  /**
   * Refresh because a token named a `kid` absent from the cached set
   * (token-validation.md 2.1, 5.3; INC-2402). The lookup is retried once by
   * the caller. Forced refreshes are throttled so random `kid` floods
   * cannot hammer the JWKS endpoint. A failed refresh keeps the previous
   * snapshot in place; the unknown key still cannot verify the token.
   *
   * @returns {Promise<void>}
   */
  async #refreshForUnknownKid() {
    if (this.#refreshInFlight) {
      await this.#refreshInFlight.catch(() => {});
      return;
    }
    const now = Date.now();
    if (now - this.#lastForcedRefreshAt < this.#forcedRefreshThrottleMs) {
      return;
    }
    this.#lastForcedRefreshAt = now;
    try {
      await this.refresh();
    } catch {
      throw new AuthError(codes.INVALID_TOKEN, 'unknown_key');
    }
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
    if (!jwk && header?.kid) {
      await this.#refreshForUnknownKid();
      jwk = selectKey(this.#keys, header);
    }
    if (!jwk) {
      throw new AuthError(codes.INVALID_TOKEN, 'unknown_key');
    }
    let alg;
    try {
      alg = resolveVerificationAlg(jwk, header?.alg);
    } catch {
      throw new AuthError(codes.INVALID_TOKEN, 'alg_key_mismatch');
    }
    return { key: toPublicKey(jwk), jwk, alg };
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
