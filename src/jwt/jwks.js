import { createPublicKey } from 'node:crypto';
import { AuthError, codes } from '../util/errors.js';

const DEFAULT_CACHE_MS = 10 * 60 * 1000;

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
  return keys[0];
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
        this.#keys = document.keys.filter((key) => key && typeof key === 'object');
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
    const jwk = selectKey(this.#keys, header);
    if (!jwk) {
      throw new AuthError(codes.INVALID_TOKEN, 'unknown_key');
    }
    return { key: toPublicKey(jwk), jwk, alg: header.alg };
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
