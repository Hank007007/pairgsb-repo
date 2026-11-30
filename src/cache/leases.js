'use strict';

/**
 * A lease-aware cache of secret entries.
 *
 * Each entry records the value, the lease id, the issue time, the lease
 * duration, and the absolute expiry.
 */
class LeaseCache {
  constructor(options = {}) {
    this.clock = options.clock || (() => Date.now());
    this.entries = new Map();
  }

  /**
   * Read an entry if it is still fresh.
   *
   * @param {{tenant: string, mount: string, pathString: string}} parsed
   * @returns {object|null}
   */
  get(parsed) {
    const key = parsed.mount + '|' + parsed.pathString;
    const entry = this.entries.get(key);
    if (!entry) {
      return null;
    }
    if (this.clock() >= entry.validUntil) {
      return null;
    }
    return entry;
  }

  /**
   * Store an entry for the parsed reference.
   *
   * @param {{tenant: string, mount: string, pathString: string}} parsed
   * @param {{value: object, leaseId?: string, leaseDuration: number, dynamic?: boolean}} options
   * @returns {object} the stored entry
   */
  put(parsed, options) {
    const now = this.clock();
    const key = parsed.mount + '|' + parsed.pathString;
    const leaseDuration = options.leaseDuration || 0;
    const entry = {
      key,
      tenant: parsed.tenant,
      mount: parsed.mount,
      pathString: parsed.pathString,
      value: options.value,
      leaseId: options.leaseId || null,
      dynamic: Boolean(options.dynamic),
      issuedAt: now,
      leaseDuration,
      expiresAt: now + leaseDuration * 1000,
      validUntil: now + leaseDuration * 1000,
    };
    this.entries.set(key, entry);
    return entry;
  }

  /**
   * Drop entries under a tenant/path prefix.
   *
   * @param {string} tenant
   * @param {string} pathPrefix
   * @returns {number} number of entries removed
   */
  invalidate(tenant, pathPrefix) {
    let removed = 0;
    for (const [key, entry] of this.entries) {
      if (entry.pathString.startsWith(pathPrefix)) {
        this.entries.delete(key);
        removed += 1;
      }
    }
    return removed;
  }
}

module.exports = {
  LeaseCache,
};
