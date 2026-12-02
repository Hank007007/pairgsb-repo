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

  /**
   * Installs externally supplied material for a version. Used by rotation to
   * commit material that was staged in a throwaway store, guaranteeing the
   * wrapping key used during planning is the one that becomes live.
   */
  installVersion(kekId, keyVersion, material) {
    const kek = this.#require(kekId);
    if (!Buffer.isBuffer(material) || material.length !== 32) {
      throw new TypeError('key material must be a 32-byte Buffer');
    }
    kek.material.set(keyVersion, Buffer.from(material));
    kek.active = Math.max(kek.active, keyVersion);
    return keyVersion;
  }

  /**
   * Exposes the material for a version so staged keys can be transferred into
   * another store. Only the rotation machinery calls this.
   */
  exportMaterial(kekId, keyVersion) {
    const material = this.material(kekId, keyVersion);
    return material ? Buffer.from(material) : null;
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
