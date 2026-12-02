import { KeyNotFoundError } from '../errors.js';

/**
 * Moves a KEK to a new active version and re-wraps the DEKs the process is
 * holding for it. The previous version is retired once the new one is active.
 *
 * The operation returns a report describing what was touched, so callers can
 * surface it in audit logs.
 */
export async function rotateKek({ kms, provider, store }, kekId, options = {}) {
  const { keyVersion = null } = options;
  const keyService = kms.store;
  if (!keyService.hasKek(kekId)) throw new KeyNotFoundError(`unknown KEK: ${kekId}`);

  const fromVersion = keyService.activeVersion(kekId);
  const toVersion =
    keyVersion === null
      ? keyService.addVersion(kekId, fromVersion + 1)
      : ensureVersion(keyService, kekId, keyVersion);

  if (toVersion === fromVersion) {
    return {
      kekId,
      fromVersion,
      toVersion,
      cacheEntries: 0,
      storedCiphertexts: 0
    };
  }

  const rewrapped = provider.rewrapCached(kekId, toVersion);
  for (const item of rewrapped) {
    provider.cache.set(item.current.address, {
      ...item.current,
      keyVersion: item.previous.keyVersion
    });
  }

  keyService.retireVersion(kekId, fromVersion);

  return {
    kekId,
    fromVersion,
    toVersion,
    cacheEntries: rewrapped.length,
    storedCiphertexts: 0
  };
}

function ensureVersion(keyService, kekId, keyVersion) {
  if (!Number.isInteger(keyVersion) || keyVersion < 1) {
    throw new TypeError('keyVersion must be a positive integer');
  }
  keyService.addVersion(kekId, keyVersion);
  return keyVersion;
}
