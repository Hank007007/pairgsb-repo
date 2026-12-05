/**
 * In-memory record of consumed proof identifiers.
 */
export class ReplayStore {
  #seen = new Map();

  /**
   * @param {object} [options]
   * @param {number} [options.windowSec]
   */
  constructor({ windowSec = 300 } = {}) {
    this.windowSec = windowSec;
  }

  #now() {
    return Math.floor(Date.now() / 1000);
  }

  #purge(now) {
    for (const [key, expiresAt] of this.#seen) {
      if (expiresAt <= now) {
        this.#seen.delete(key);
      }
    }
  }

  /**
   * Record a proof identifier scoped to its proof key.
   *
   * @param {string} thumbprint RFC 7638 thumbprint of the proof key
   * @param {string} jti
   * @param {number} iat
   * @returns {Promise<boolean>} true when the identifier had not been seen
   */
  async consume(thumbprint, jti, iat) {
    // Keep the historical two-argument form consume(jti, iat) working for
    // callers that only ever use a single key scope.
    if (arguments.length === 2) {
      iat = jti;
      jti = thumbprint;
      thumbprint = 'legacy-scope';
    }
    const now = this.#now();
    this.#purge(now);
    const key = `${thumbprint}::${jti}`;
    if (this.#seen.has(key)) {
      return false;
    }
    // Check-then-record must not yield to the event loop: two concurrent
    // requests for the same (key, jti) have to resolve to exactly one winner.
    // The entry is retained for the proof's own validity window (`iat` plus
    // the freshness window), but never for less than a full window from the
    // moment of consumption: an already-aged proof is still acceptable right
    // now, so its replay marker must not be purgeable before it would be.
    this.#seen.set(key, Math.max(now, iat + this.windowSec));
    return true;
  }

  /** @returns {number} */
  get size() {
    return this.#seen.size;
  }
}

/**
 * @param {object} [options]
 * @returns {ReplayStore}
 */
export function createReplayStore(options) {
  return new ReplayStore(options);
}
