import { randomBytes } from 'node:crypto';

import { KeyNotFoundError } from '../errors.js';

/**
 * In-memory stand-in for the external key service.
 *
 * A KEK is a map of version -> 32-byte key material, plus a pointer to the
 * version that new wraps should use. Material never leaves this module except
 * as the result of an explicit operation.
 */
export class LocalKeyStore {
  #keks = new Map();

  createKek(kekId, versions = [1]) {
    if (!kekId) throw new TypeError('kekId is required');
    const material = new Map();
    for (const version of versions) {
      material.set(version, randomBytes(32));
    }
    const active = Math.max(...versions);
    this.#keks.set(kekId, { material, active });
    return { kekId, activeVersion: active, versions: [...material.keys()] };
  }

  hasKek(kekId) {
    return this.#keks.has(kekId);
  }

  listKeks() {
    return [...this.#keks.keys()];
  }

  activeVersion(kekId) {
    const kek = this.#require(kekId);
    return kek.active;
  }

  versions(kekId) {
    const kek = this.#require(kekId);
    return [...kek.material.keys()].sort((a, b) => a - b);
  }

  material(kekId, keyVersion) {
    const kek = this.#require(kekId);
    const bytes = kek.material.get(keyVersion);
    if (!bytes) return null;
    return bytes;
  }

  addVersion(kekId, keyVersion) {
    const kek = this.#require(kekId);
    if (!kek.material.has(keyVersion)) {
      kek.material.set(keyVersion, randomBytes(32));
    }
    kek.active = Math.max(kek.active, keyVersion);
    return keyVersion;
  }

  retireVersion(kekId, keyVersion) {
    const kek = this.#require(kekId);
    if (keyVersion === kek.active) {
      throw new Error('cannot retire the active version');
    }
    kek.material.delete(keyVersion);
  }

  #require(kekId) {
    const kek = this.#keks.get(kekId);
    if (!kek) {
      throw new KeyNotFoundError(`unknown KEK: ${kekId}`);
    }
    return kek;
  }
}
