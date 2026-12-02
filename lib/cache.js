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
  keyFor(method, pattern) {
    return `${String(method).toUpperCase()} ${pattern}`;
  }

  /**
   * @param {string} method
   * @param {string} pattern
   */
  get(method, pattern) {
    return this.#entries.get(this.keyFor(method, pattern)) ?? null;
  }

  /**
   * @param {string} method
   * @param {string} pattern
   * @param {unknown} entry
   */
  set(method, pattern, entry) {
    this.#entries.set(this.keyFor(method, pattern), entry);
    return entry;
  }

  /**
   * @param {string} method
   * @param {string} pattern
   */
  has(method, pattern) {
    return this.#entries.has(this.keyFor(method, pattern));
  }

  clear() {
    this.#entries.clear();
  }

  get size() {
    return this.#entries.size;
  }
}
