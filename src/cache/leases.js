'use strict';

const FRESHNESS_MARGIN_MS = 30 * 1000;

/**
 * Build the cache key for a parsed reference: tenant|mount|path
 * (lease.md 4.2). All three components are always present.
 *
 * @param {{tenant: string, mount: string, pathString: string}} parsed
 * @returns {string}
 */
function cacheKey(parsed) {
  return parsed.tenant + '|' + parsed.mount + '|' + parsed.pathString;
}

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
 * An entry is fresh until issuedAt + leaseDuration - 30s (lease.md 4.4).
   *
   * @param {{tenant: string, mount: string, pathString: string}} parsed
   * @returns {object|null}
   */
  get(parsed) {
    const entry = this.entries.get(cacheKey(parsed));
    if (!entry) {
      return null;
    }
    if (this.clock() >= entry.validUntil) {
      return null;
    }
    return entry;
  }

  /**
   * Read an entry regardless of freshness. Used by the read path to
   * apply the stale-once allowance for static entries (lease.md 4.4).
   *
   * @param {{tenant: string, mount: string, pathString: string}} parsed
   * @returns {object|null}
   */
  peek(parsed) {
    return this.entries.get(cacheKey(parsed)) || null;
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
    const key = cacheKey(parsed);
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
      validUntil: now + leaseDuration * 1000 - FRESHNESS_MARGIN_MS,
      staleSpent: false,
    };
    this.entries.set(key, entry);
    return entry;
  }

  /**
   * Drop entries under a tenant/path prefix. Invalidation is
   * tenant-scoped: other tenants' entries are left intact (lease.md 4.2).
   *
   * @param {string} tenant
   * @param {string} pathPrefix
   * @returns {number} number of entries removed
   */
  invalidate(tenant, pathPrefix) {
    let removed = 0;
    for (const [key, entry] of this.entries) {
      if (entry.tenant === tenant && entry.pathString.startsWith(pathPrefix)) {
        this.entries.delete(key);
        removed += 1;
      }
    }
    return removed;
  }
}

module.exports = {
  LeaseCache,
  cacheKey,
  FRESHNESS_MARGIN_MS,
};
