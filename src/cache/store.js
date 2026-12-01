'use strict';

const { keyFor } = require('../cache/key');
const { hasCredentials } = require('../cache/policy');

// Internal storage-only Vary segment that keeps entries stored for
// credentialed requests in a different slot from anonymous ones. Credentials
// never appear in the logical key defined by docs/cache-key.md; this only
// partitions the storage map (DESIGN.md section 6).
const CREDENTIAL_MARKER = '__cred__';

// Storage key = logical key for the Vary dimensions, plus a fixed credential
// segment. The marker is appended after keyFor's sorted Vary segment so it
// never participates in header-name ordering.
function storageKeyFor(req, vary, credentialed) {
  const logical = keyFor(req, vary);
  return credentialed ? logical + ' ' + CREDENTIAL_MARKER : logical;
}

class Store {
  constructor(options) {
    const opts = options || {};
    this.clock = typeof opts.now === 'function' ? opts.now : () => Date.now();
    this.entries = new Map();
    // Bumped on every purge; in-flight fetches capture the value at dispatch
    // and must not write back once it changed (docs/purging.md section 4.4).
    this.generation = 0;
  }

  // Look up a stored entry by complete key.
  get(key) {
    return this.entries.get(key) || null;
  }

  // Drop a single entry by complete key. Does not bump the generation; callers
  // replacing an entry within their own fetch use purge for invalidation.
  delete(key) {
    return this.entries.delete(key);
  }

  // Find the entry matching a request among the entries for a method + target.
  // Keys already carry every Vary dimension, so matching is a key-equality
  // check rather than a URL-only lookup (docs/cache-key.md section 2.4).
  lookup(req) {
    const method = String((req && req.method) || 'GET').toUpperCase();
    const target = String((req && req.target) || '/');
    const base = method + ' ' + target;
    const credentialed = hasCredentials(req);
    for (const [key, entry] of this.entries) {
      if (key !== base && !key.startsWith(base + ' ')) continue;
      if (Boolean(entry.credentialed) !== credentialed) continue;
      if (storageKeyFor(req, entry.vary, credentialed) === key) return entry;
    }
    return null;
  }

  // Record a response under its complete key. `vary` is the lower-cased Vary
  // name list; `ttl` is the lifetime in seconds as determined at store time.
  // `generationAtFetch` is the store generation observed when the origin
  // request was dispatched; a newer generation means a purge happened and the
  // stale content must not be resurrected.
  put(key, req, resp, vary, ttl, generationAtFetch, credentialed) {
    if (generationAtFetch !== undefined && generationAtFetch !== this.generation) {
      return null;
    }
    const now = this.clock();
    const entry = {
      key,
      req,
      resp,
      vary: Array.isArray(vary) ? vary.slice() : [],
      storedAt: now,
      ttlAtStore: ttl,
      generation: this.generation,
      credentialed: credentialed === undefined ? hasCredentials(req) : Boolean(credentialed),
    };
    this.entries.set(key, entry);
    return entry;
  }

  // True when `key` may be removed under `prefix`. A full-key prefix (it
  // contains the method segment) may only continue inside the request target,
  // so the next character is a target boundary ('/' or '?') or end of key; a
  // space would enter the Vary segment, which belongs to other tenants and is
  // never matched by a URL prefix. A bare URL prefix matches the target of
  // entries without a Vary segment under the same restriction.
  matchesPrefix(key, prefix) {
    const atTargetBoundary = (text, p) => {
      if (text.length === p.length) return true;
      const next = text[p.length];
      return next === '/' || next === '?';
    };

    if (prefix.indexOf(' ') !== -1) {
      return key.startsWith(prefix) && atTargetBoundary(key, prefix);
    }

    const firstSpace = key.indexOf(' ');
    const varyStart = key.indexOf(' ', firstSpace + 1);
    if (varyStart !== -1) return false;
    const target = key.slice(firstSpace + 1);
    return target.startsWith(prefix) && atTargetBoundary(target, prefix);
  }

  // Remove entries addressed by a full-key prefix. A complete key addresses
  // exactly one entry; a bare URL prefix addresses only unvaried entries
  // sharing the same request target at a path boundary.
  purge(prefix) {
    this.generation += 1;
    let removed = 0;
    for (const key of Array.from(this.entries.keys())) {
      if (this.matchesPrefix(key, prefix)) {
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

module.exports = { Store, storageKeyFor, CREDENTIAL_MARKER };
