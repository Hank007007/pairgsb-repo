/**
 * In-memory record of consumed proof identifiers.
 *
 * Replay protection is scoped per proof key: the identity of a consumed
 * proof is the tuple `(proof key thumbprint, jti)` (dpop-verification.md
 * 3.4). The check-and-record step is synchronous, so concurrent requests
 * carrying the same tuple have exactly one winner.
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
   * Modern form: `consume(thumbprint, jti, iat, [ttlSec])`, keyed by the
   * proof key thumbprint. The legacy two-argument form `consume(jti, iat)`
   * is still accepted and shares a single unscoped namespace, so older
   * callers and the focused store tests keep working.
   *
   * The entry is retained until `iat + ttlSec`; the caller passes the
   * proof's own freshness window so retention always covers the longest
   * time the proof could still be accepted.
   *
   * @param {string} scope proof key thumbprint (or jti in legacy form)
   * @param {string} jti proof identifier (or iat in legacy form)
   * @param {number} iat
   * @param {number} [ttlSec]
   * @returns {Promise<boolean>} true when the identifier had not been seen
   */
  async consume(scope, jti, iat, ttlSec) {
    let keyScope;
    let keyJti;
    let issuedAt;
    let retentionSec;
    if (arguments.length === 2) {
      keyScope = '';
      keyJti = scope;
      issuedAt = jti;
      retentionSec = this.windowSec;
    } else {
      keyScope = scope;
      keyJti = jti;
      issuedAt = iat;
      retentionSec = Number.isFinite(ttlSec) ? ttlSec : this.windowSec;
    }

    const now = this.#now();
    this.#purge(now);
    const recordKey = `${keyScope}\u0000${keyJti}`;
    if (this.#seen.has(recordKey)) {
      return false;
    }
    // No await between the membership check and the insertion: the whole
    // check-then-record sequence runs atomically on the event loop.
    this.#seen.set(recordKey, issuedAt + retentionSec);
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
