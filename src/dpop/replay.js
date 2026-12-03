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
   * Record a proof identifier.
   *
   * @param {string} jti
   * @param {number} iat
   * @returns {Promise<boolean>} true when the identifier had not been seen
   */
  async consume(jti, iat) {
    const now = this.#now();
    this.#purge(now);
    if (this.#seen.has(jti)) {
      return false;
    }
    await Promise.resolve();
    this.#seen.set(jti, iat + this.windowSec);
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
