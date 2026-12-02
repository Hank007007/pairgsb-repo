import { StorageError } from '../errors.js';
import { randomId } from '../util/bytes.js';

/**
 * Persisted ciphertext records.
 *
 * A record keeps the envelope plus the identity of the KEK version that wrapped
 * its DEK, so rotation can find everything that still points at an old version.
 */
export class CiphertextStore {
  #records = new Map();

  put({ envelope, kekId, keyVersion, context, label }) {
    const id = label ?? randomId(12);
    this.#records.set(id, {
      id,
      envelope,
      kekId,
      keyVersion,
      context,
      updatedAt: 0
    });
    return id;
  }

  get(id) {
    return this.#records.get(id);
  }

  delete(id) {
    return this.#records.delete(id);
  }

  list({ kekId } = {}) {
    const all = [...this.#records.values()];
    if (kekId === undefined) return all;
    return all.filter((record) => record.kekId === kekId);
  }

  /**
   * Applies a mutation to a record and stores the result. Mutations are applied
   * to a copy so a failure leaves the record untouched.
   */
  update(id, mutate) {
    const current = this.#records.get(id);
    if (!current) throw new StorageError(`no record ${id}`);
    const next = mutate({ ...current });
    if (!next || typeof next !== 'object') {
      throw new StorageError(`record ${id} mutation produced no value`);
    }
    this.#records.set(id, next);
    return next;
  }

  size() {
    return this.#records.size;
  }
}
