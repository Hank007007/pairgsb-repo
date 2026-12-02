import { KeyNotFoundError } from '../errors.js';
import { decodeEnvelope, encodeEnvelope } from '../seal/envelope.js';
import { LocalKeyStore } from './key-store.js';
import { KeyService } from './kms.js';

/**
 * Moves a KEK to a new active version and re-wraps all live material the
 * process is responsible for it: cached DEKs and persisted ciphertexts.
 *
 * Rotation is all-or-nothing. Every re-wrap and storage write is planned
 * before any state changes; if a plan step fails nothing is touched, and if a
 * commit step fails the previous state is restored. The old version is only
 * retired once the new material is fully in place.
 *
 * The operation returns a report describing what was touched, so callers can
 * surface it in audit logs.
 */
export async function rotateKek({ kms, provider, store }, kekId, options = {}) {
  const { keyVersion = null } = options;
  const keyService = kms.store;
  if (!keyService.hasKek(kekId)) throw new KeyNotFoundError(`unknown KEK: ${kekId}`);

  const fromVersion = keyService.activeVersion(kekId);
  const toVersion = keyVersion === null ? fromVersion + 1 : ensureVersion(keyVersion);

  if (toVersion === fromVersion) {
    return {
      kekId,
      fromVersion,
      toVersion,
      cacheEntries: 0,
      storedCiphertexts: 0
    };
  }

  // The new version's material is staged in a throwaway store so a failed
  // rotation leaves the live key service untouched (all-or-nothing, §4.2).
  const stagingStore = new LocalKeyStore();
  stagingStore.createKek(kekId, [toVersion]);
  const stagingKms = new KeyService(stagingStore);

  const cachePlan = provider.planCacheRewrap(kekId, toVersion, stagingKms);
  const storePlan = planStoredRewrap(
    { kms, stagingKms, store },
    kekId,
    fromVersion,
    toVersion
  );

  let cacheRollback = null;
  const storeRollback = [];
  try {
    cacheRollback = provider.commitCacheRewrap(cachePlan);
    for (const step of storePlan) {
      store.update(step.id, (record) => {
        storeRollback.push({ id: step.id, record: { ...record } });
        return {
          ...record,
          envelope: step.nextEnvelope,
          keyVersion: toVersion,
          updatedAt: Date.now()
        };
      });
    }
  } catch (error) {
    for (const step of storeRollback.reverse()) {
      store.update(step.id, () => step.record);
    }
    if (cacheRollback) provider.rollbackCacheRewrap(cachePlan, cacheRollback);
    throw error;
  }

  const stagedMaterial = stagingStore.exportMaterial(kekId, toVersion);
  keyService.installVersion(kekId, toVersion, stagedMaterial);
  keyService.retireVersion(kekId, fromVersion);

  return {
    kekId,
    fromVersion,
    toVersion,
    cacheEntries: cachePlan.length,
    storedCiphertexts: storePlan.length
  };
}

function ensureVersion(keyVersion) {
  if (!Number.isInteger(keyVersion) || keyVersion < 1) {
    throw new TypeError('keyVersion must be a positive integer');
  }
  return keyVersion;
}

/**
 * Re-wraps every persisted ciphertext still pointing at the old KEK version.
 * Only the wrapped DEK and the recorded version change: the payload nonce,
 * ciphertext, tag and context stay untouched, so the existing authentication
 * tag remains valid. Planning touches no storage.
 */
function planStoredRewrap({ kms, stagingKms, store }, kekId, fromVersion, toVersion) {
  return store
    .list({ kekId })
    .filter((record) => record.keyVersion === fromVersion)
    .map((record) => {
      const decoded = decodeEnvelope(record.envelope);
      const dek = kms.unwrap(kekId, fromVersion, decoded.wrappedDek);
      const wrappedDek = stagingKms.wrap(kekId, toVersion, dek);
      const nextEnvelope = encodeEnvelope({ ...decoded, wrappedDek, keyVersion: toVersion });
      return { id: record.id, nextEnvelope };
    });
}
