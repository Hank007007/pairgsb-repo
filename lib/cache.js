/**
 * Compiled-pattern cache.
 *
 * Registration compiles a path pattern once per key. See
 * docs/routing-spec.md §7.1 for which routes may share an entry.
 */

export class CompileCache {
  /** @type {Map<string, unknown>} */
  #entries = new Map();

  /**
   * @param {string} method
   * @param {string} pattern
   * @returns {string}
   */
  #legacyKey(method, pattern) {
    return `legacy ${String(method).toUpperCase()} ${String(pattern)}`;
  }

  /**
   * @param {string} tenant
   * @param {string} host
   * @param {string} method
   * @param {string} pattern
   * @returns {string}
   */
  keyFor(tenant, host, method, pattern) {
    if (arguments.length === 2) {
      return this.#legacyKey(tenant, host);
    }

    return JSON.stringify([
      String(tenant),
      String(host),
      String(method).toUpperCase(),
      String(pattern),
    ]);
  }

  /**
   * @param {string} tenant
   * @param {string} host
   * @param {string} method
   * @param {string} pattern
   */
  get(tenant, host, method, pattern) {
    if (arguments.length === 2) {
      return this.#entries.get(this.#legacyKey(tenant, host)) ?? null;
    }

    return this.#entries.get(this.keyFor(tenant, host, method, pattern)) ?? null;
  }

  /**
   * @param {string} tenant
   * @param {string} host
   * @param {string} method
   * @param {string} pattern
   * @param {unknown} entry
   */
  set(tenant, host, method, pattern, entry) {
    if (arguments.length === 3) {
      entry = pattern;
      this.#entries.set(this.#legacyKey(tenant, host), entry);
      return entry;
    }

    this.#entries.set(this.keyFor(tenant, host, method, pattern), entry);
    return entry;
  }

  /**
   * @param {string} tenant
   * @param {string} host
   * @param {string} method
   * @param {string} pattern
   */
  has(tenant, host, method, pattern) {
    if (arguments.length === 2) {
      return this.#entries.has(this.#legacyKey(tenant, host));
    }

    return this.#entries.has(this.keyFor(tenant, host, method, pattern));
  }

  clear() {
    this.#entries.clear();
  }

  get size() {
    return this.#entries.size;
  }
}
