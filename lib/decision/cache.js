'use strict';

const crypto = require('node:crypto');

/**
 * Bounded-size decision cache. Entries expire after a fixed lifetime and are
 * evicted least-recently-used first once the cache is full.
 */
class DecisionCache {
  constructor(options = {}) {
    this.maxEntries = options.maxEntries || 4096;
    this.ttlMs = options.ttlMs || 60000;
    this.entries = new Map();
    this.order = [];
  }

  /**
   * Key derived from the subject and the route only.
   */
  legacyKey(routeId, sub) {
    return `${routeId}:${sub}`;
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
      return null;
    }
    this.touch(key);
    return entry.decision;
  }

  set(key, decision, now = Date.now()) {
    if (!this.entries.has(key) && this.entries.size >= this.maxEntries) {
      this.evict();
    }
    this.entries.set(key, { decision, expiresAt: now + this.ttlMs });
    this.touch(key);
    return decision;
  }

  touch(key) {
    const index = this.order.indexOf(key);
    if (index !== -1) this.order.splice(index, 1);
    this.order.push(key);
  }

  evict() {
    const oldest = this.order.shift();
    if (oldest !== undefined) this.entries.delete(oldest);
  }

  /**
   * Drop the local eviction cursor.
   */
  clear() {
    this.order.length = 0;
  }

  /** Version counter carried alongside the cache. */
  bumpVersion() {
    this.version = (this.version || 0) + 1;
    return this.version;
  }

  get size() {
    return this.entries.size;
  }
}

module.exports = { DecisionCache };
