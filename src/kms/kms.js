import { createCipheriv, createDecipheriv, randomBytes } from 'node:crypto';
import { IntegrityError, KeyNotFoundError, KeyVersionError } from '../errors.js';
import { b64u, unb64u } from '../util/bytes.js';

const WRAP_ALG = 'aes-256-gcm';
const WRAP_IV_BYTES = 12;
const WRAP_TAG_BYTES = 16;

/**
 * Wraps and unwraps DEK material against a local key store.
 *
 * Wrapped form: base64url(iv || tag || ciphertext), where the AAD is
 * `dekfence/wrap/v1|<kekId>|<keyVersion>`.
 */
export class KeyService {
  #store;

  constructor(store) {
    if (!store) throw new TypeError('store is required');
    this.#store = store;
  }

  get store() {
    return this.#store;
  }

  /**
   * Generates fresh DEK material and wraps it under the KEK's active version.
   */
  generateDataKey(kekId) {
    if (!this.#store.hasKek(kekId)) throw new KeyNotFoundError(`unknown KEK: ${kekId}`);
    const keyVersion = this.#store.activeVersion(kekId);
    const dek = randomBytes(32);
    const wrapped = this.wrap(kekId, keyVersion, dek);
    return { dek, wrappedDek: wrapped, keyVersion };
  }

  wrap(kekId, keyVersion, dek) {
    const material = this.#store.material(kekId, keyVersion);
    if (!material) {
      if (!this.#store.hasKek(kekId)) throw new KeyNotFoundError(`unknown KEK: ${kekId}`);
      throw new KeyVersionError(`KEK ${kekId} has no version ${keyVersion}`);
    }
    const iv = randomBytes(WRAP_IV_BYTES);
    const cipher = createCipheriv(WRAP_ALG, material, iv);
    cipher.setAAD(wrapAad(kekId, keyVersion));
    const body = Buffer.concat([cipher.update(dek), cipher.final()]);
    const tag = cipher.getAuthTag();
    return b64u(Buffer.concat([iv, tag, body]));
  }

  unwrap(kekId, keyVersion, wrappedDek) {
    const material = this.#store.material(kekId, keyVersion);
    if (!material) {
      if (!this.#store.hasKek(kekId)) throw new KeyNotFoundError(`unknown KEK: ${kekId}`);
      throw new KeyVersionError(`KEK ${kekId} has no version ${keyVersion}`);
    }
    let blob;
    try {
      blob = unb64u(wrappedDek);
    } catch {
      throw new KeyVersionError('wrapped DEK is not valid base64url');
    }
    if (blob.length <= WRAP_IV_BYTES + WRAP_TAG_BYTES) {
      throw new KeyVersionError('wrapped DEK is truncated');
    }
    const iv = blob.subarray(0, WRAP_IV_BYTES);
    const tag = blob.subarray(WRAP_IV_BYTES, WRAP_IV_BYTES + WRAP_TAG_BYTES);
    const body = blob.subarray(WRAP_IV_BYTES + WRAP_TAG_BYTES);
    try {
      const decipher = createDecipheriv(WRAP_ALG, material, iv);
      decipher.setAAD(wrapAad(kekId, keyVersion));
      decipher.setAuthTag(tag);
      return Buffer.concat([decipher.update(body), decipher.final()]);
    } catch {
      throw new IntegrityError('wrapped DEK failed authentication');
    }
  }

  /**
   * Re-wraps existing DEK material from one version to another without
   * changing the DEK itself.
   */
  rewrap(kekId, fromVersion, toVersion, wrappedDek) {
    const dek = this.unwrap(kekId, fromVersion, wrappedDek);
    return this.wrap(kekId, toVersion, dek);
  }

  /**
   * Checks whether a version is currently held for a KEK.
   */
  knowsVersion(kekId, keyVersion) {
    return this.#store.material(kekId, keyVersion) !== null;
  }
}

function wrapAad(kekId, keyVersion) {
  return Buffer.from(`dekfence/wrap/v1|${kekId}|${keyVersion}`, 'utf8');
}
