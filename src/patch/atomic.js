import { deepClone, applyOperation, applyPatch } from './apply.js';
import { PatchError } from '../errors.js';

/**
 * Apply a patch as one transaction (§7.1).
 *
 * The caller's document is never mutated: the whole patch runs on a deep
 * clone, and the clone is returned only when every operation succeeds. Any
 * failure leaves the caller-owned document byte-for-byte identical to the
 * one passed in. `test` ops therefore evaluate against the live, in-flight
 * state of the transaction (§6.3), not against a stale snapshot.
 */
export function runAll(document, patch, ctx = {}) {
  if (!Array.isArray(patch)) {
    return { ok: false, error: new PatchError('patch must be an array of operations') };
  }

  const result = applyPatch(deepClone(document), patch, ctx);
  if (!result.ok) {
    return { ok: false, error: result.error };
  }
  return { ok: true, document: result.document };
}

export { applyOperation };
