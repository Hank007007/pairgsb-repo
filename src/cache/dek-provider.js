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
    return this.#cache.getOrLoad(address, () => {
      const generated = this.#kms.generateDataKey(kekId);
      return {
        address,
        kekId,
        keyVersion: generated.keyVersion,
        dek: generated.dek,
        wrappedDek: generated.wrappedDek,
        context,
        scope: 'tuple',
        usedNonces: new Set()
      };
    });
  }

  /**
   * Resolves DEK material for a ciphertext header. The header's version names
   * the wrapper, so it is used for lookup; the key service decides whether that
   * version still exists.
   */
  async forDecrypt(context, kekId, keyVersion, wrappedDek) {
    const tupleAddress = this.#cache.cacheKey({ context, kekId, keyVersion });
    const tupleEntry = this.#cache.get(tupleAddress);
    if (tupleEntry && tupleEntry.scope === 'tuple' && tupleEntry.wrappedDek === wrappedDek) {
      return tupleEntry;
    }

    const address = this.#cache.cacheKey({ context, kekId, keyVersion, wrappedDek });
    return this.#cache.getOrLoad(address, () => {
      const dek = this.#kms.unwrap(kekId, keyVersion, wrappedDek);
      return { address, kekId, keyVersion, dek, wrappedDek, context, scope: 'wrapped' };
    });
  }

  /**
   * Plans the re-wrap of every cached entry for a KEK onto a new version.
   *
   * Planning only performs key-service work; no cache state changes here, so
   * a failure leaves the cache exactly as it was and rotation can report
   * failure atomically.
   */
  planCacheRewrap(kekId, toVersion, keyService = this.#kms) {
    return this.#cache.entries()
      .filter(([, entry]) => entry.kekId === kekId && entry.keyVersion !== toVersion)
      .map(([address, entry]) => {
        const wrappedDek = keyService.wrap(kekId, toVersion, entry.dek);
        const nextAddress = this.#cache.cacheKey({
          context: entry.context,
          kekId,
          keyVersion: toVersion,
          wrappedDek: entry.scope === 'tuple' ? undefined : wrappedDek
        });
        return {
          previousAddress: address,
          previous: entry,
          nextAddress,
          next: {
            ...entry,
            keyVersion: toVersion,
            wrappedDek,
            address: nextAddress
          }
        };
      });
  }

  /**
   * Applies a prepared re-wrap plan to the cache. Returns a rollback plan so
   * a failed rotation can restore the previous state.
   */
  commitCacheRewrap(plan) {
    const rollback = [];
    for (const [address, entry] of this.#cache.entries()) {
      const item = plan.find((step) => step.previousAddress === address);
      if (item) {
        rollback.push({ address, entry });
        this.#cache.delete(address);
      }
    }
    for (const step of plan) {
      this.#cache.set(step.nextAddress, step.next);
    }
    return rollback;
  }

  /**
   * Restores cache entries captured by {@link commitCacheRewrap}.
   */
  rollbackCacheRewrap(plan, rollback) {
    for (const step of plan) {
      this.#cache.delete(step.nextAddress);
    }
    for (const item of rollback) {
      this.#cache.set(item.address, item.entry);
    }
  }

  describe() {
    return canonicalJson({ size: this.#cache.size, capacity: this.#cache.capacity });
  }
}
