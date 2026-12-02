import { canonicalJson } from '../util/canonical.js';
import { DekCache } from './dek-cache.js';

/**
 * Sits between the sealing code and the key service. It turns a (context, KEK)
 * request into DEK material, generating and wrapping a fresh DEK when the cache
 * cannot serve one.
 */
export class DekProvider {
  #kms;
  #cache;

  constructor({ kms, cache } = {}) {
    if (!kms) throw new TypeError('kms is required');
    this.#kms = kms;
    this.#cache = cache ?? new DekCache();
  }

  get cache() {
    return this.#cache;
  }

  /**
   * Returns the cache address and a loader for an encryption context.
   */
  addressFor(context, kekId, keyVersion) {
    const entry = { context, kekId, keyVersion };
    return this.#cache.cacheKey(entry);
  }

  /**
   * Resolves DEK material for encrypting under the given context.
   */
  async forEncrypt(context, kekId) {
    const keyVersion = this.#kms.store.activeVersion(kekId);
    const address = this.#cache.cacheKey({ context, kekId, keyVersion });
    const cached = this.#cache.get(address);
    if (cached) return { ...cached, address };
    return this.#cache.getOrLoad(address, () => {
      const generated = this.#kms.generateDataKey(kekId);
      return {
        address,
        kekId,
        keyVersion: generated.keyVersion,
        dek: generated.dek,
        wrappedDek: generated.wrappedDek,
        context
      };
    });
  }

  /**
   * Resolves DEK material for a ciphertext header. The header's version names
   * the wrapper, so it is used for lookup; the key service decides whether that
   * version still exists.
   */
  async forDecrypt(context, kekId, keyVersion, wrappedDek) {
    const address = this.#cache.cacheKey({ context, kekId, keyVersion });
    const cached = this.#cache.get(address);
    if (cached) return { ...cached, address };
    const dek = this.#kms.unwrap(kekId, keyVersion, wrappedDek);
    const entry = { address, kekId, keyVersion, dek, wrappedDek, context };
    this.#cache.set(address, entry);
    return entry;
  }

  /**
   * Re-wraps every cached entry for a KEK onto a new version.
   */
  rewrapCached(kekId, toVersion) {
    const rewrapped = [];
    for (const [address, entry] of this.#cache.entries()) {
      if (entry.kekId !== kekId) continue;
      const wrappedDek = this.#kms.wrap(kekId, toVersion, entry.dek);
      const nextAddress = this.#cache.cacheKey({
        context: entry.context,
        kekId,
        keyVersion: toVersion
      });
      this.#cache.delete(address);
      const current = { ...entry, keyVersion: toVersion, wrappedDek, address: nextAddress };
      this.#cache.set(nextAddress, current);
      rewrapped.push({ previous: entry, current });
    }
    return rewrapped;
  }

  describe() {
    return canonicalJson({ size: this.#cache.size, capacity: this.#cache.capacity });
  }
}
