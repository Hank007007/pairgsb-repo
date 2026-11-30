'use strict';

class Store {
  constructor(options) {
    const opts = options || {};
    this.clock = typeof opts.now === 'function' ? opts.now : () => Date.now();
    this.entries = new Map();
  }

  // Look up a stored entry by complete key.
  get(key) {
    return this.entries.get(key) || null;
  }

  // Record a response under `key`. `vary` is the set of header names the entry
  // varies on; `ttl` is the lifetime in seconds as determined at store time.
  put(key, req, resp, vary, ttl) {
    const now = this.clock();
    const entry = {
      key,
      req,
      resp,
      vary: Array.isArray(vary) ? vary.slice() : [],
      storedAt: now,
      ttlAtStore: ttl,
    };
    this.entries.set(key, entry);
    return entry;
  }

  // Remove entries addressed by `prefix`. A complete key addresses one entry;
  // a resource path addresses everything under that path.
  purge(prefix) {
    let removed = 0;
    for (const key of Array.from(this.entries.keys())) {
      const sep = key.indexOf(' ');
      const target = sep === -1 ? key : key.slice(sep + 1);
      if (key.startsWith(prefix) || target.startsWith(prefix)) {
        this.entries.delete(key);
        removed += 1;
      }
    }
    return removed;
  }

  size() {
    return this.entries.size;
  }
}

module.exports = { Store };
