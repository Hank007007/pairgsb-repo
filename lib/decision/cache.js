'use strict';

const crypto = require('node:crypto');

/**
 * Bounded-size decision cache. Entries expire after a fixed lifetime and are
 * evicted least-recently-used first once the cache is full.
 */
class DecisionCache {
  constructor(options = {}) {
    this.maxEntries = options.maxEntries || 4096;
    this.allowTtlMs = options.allowTtlMs || 60000;
    this.denyTtlMs = options.denyTtlMs || 10000;
    this.entries = new Map();
    this.order = [];
  }

  /**
   * Key covering the subject, scope set, route, method and policy version.
   */
  cacheKey({ sub, scopes, routeId, method, version }) {
    const scopeHash = crypto
      .createHash('sha256')
      .update([...scopes].sort().join(' '))
      .digest('hex');
    return [version, routeId, method, sub, scopeHash].join('|');
  }

  get(key, now = Date.now()) {
    const entry = this.entries.get(key);
    if (!entry) return null;
    if (entry.expiresAt <= now) {
      this.entries.delete(key);
      const index = this.order.indexOf(key);
      if (index !== -1) this.order.splice(index, 1);
      return null;
    }
    this.touch(key);
    return entry.decision;
  }

  set(key, decision, now = Date.now(), ttlMs) {
    if (!this.entries.has(key) && this.entries.size >= this.maxEntries) {
      this.evict();
    }
    const ttl = ttlMs || (decision === 'deny' ? this.denyTtlMs : this.allowTtlMs);
    this.entries.set(key, { decision, expiresAt: now + ttl });
    this.touch(key);
    return decision;
  }

  touch(key) {
    const index = this.order.indexOf(key);
    if (index !== -1) this.order.splice(index, 1);
    this.order.push(key);
  }

  evict() {
    while (this.order.length > 0) {
      const oldest = this.order.shift();
      if (this.entries.has(oldest)) {
        this.entries.delete(oldest);
        return;
      }
    }
  }

  clear() {
    this.entries.clear();
    this.order.length = 0;
  }

  get size() {
    return this.entries.size;
  }
}

module.exports = { DecisionCache };
