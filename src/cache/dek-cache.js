import { createHash } from 'node:crypto';
import { canonicalJson } from '../util/canonical.js';

/**
 * Bounded, process-local cache of unwrapped DEKs.
 *
 * The cache exists to keep steady-state encryption off the key service. Entries
 * are addressed by a string key derived from the wrapped key's identity; the
 * DEK bytes themselves never appear in the key.
 */
export class DekCache {
  #entries = new Map();
  #capacity;
  #inflight = new Map();

  constructor({ capacity = 1024 } = {}) {
    if (!Number.isInteger(capacity) || capacity < 1) {
      throw new TypeError('capacity must be a positive integer');
    }
    this.#capacity = capacity;
  }

  get capacity() {
    return this.#capacity;
  }

  get size() {
    return this.#entries.size;
  }

  /**
   * Derives the cache address for an entry.
   *
   * An encryption entry is addressed by the tuple (encryption context,
   * kekId, keyVersion); a decryption entry additionally names the wrapped
   * DEK it was produced from, so two different wrapped keys can never alias
   * the same cache slot. Only the wrapped key's identity is hashed; the
   * unwrapped DEK material never appears in the key.
   */
  cacheKey({ context, kekId, keyVersion, wrappedDek }) {
    return createHash('sha256')
      .update(canonicalJson({ context, kekId, keyVersion, wrappedDek }))
      .digest('base64url');
  }

  has(address) {
    return this.#entries.has(address);
  }

  get(address) {
    const entry = this.#entries.get(address);
    if (!entry) return undefined;
    // refresh recency
    this.#entries.delete(address);
    this.#entries.set(address, entry);
    return entry;
  }

  set(address, entry) {
    if (this.#entries.has(address)) this.#entries.delete(address);
    this.#entries.set(address, entry);
    this.#evict();
    return entry;
  }

  delete(address) {
    return this.#entries.delete(address);
  }

  clear() {
    this.#entries.clear();
  }

  entries() {
    return [...this.#entries.entries()];
  }

  /**
   * Runs `factory` at most once per address among concurrent callers, caching
   * its result.
   */
  async getOrLoad(address, factory) {
    const cached = this.get(address);
    if (cached) return cached;
    const pending = this.#inflight.get(address);
    if (pending) return pending;
    const promise = (async () => {
      try {
        const entry = await factory();
        this.set(address, entry);
        return entry;
      } finally {
        this.#inflight.delete(address);
      }
    })();
    this.#inflight.set(address, promise);
    return promise;
  }

  #evict() {
    while (this.#entries.size > this.#capacity) {
      const oldest = this.#entries.keys().next().value;
      this.#entries.delete(oldest);
    }
  }
}
