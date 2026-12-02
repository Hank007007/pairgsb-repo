/**
 * Sync service entry point.
 *
 * Accepts an upstream JSON Patch, authorizes its targets, applies it as one
 * transaction, and hands the result to a persistence callback.
 */

import { runAll } from '../patch/atomic.js';
import { createGuard } from '../policy/guard.js';
import { PatchError } from '../errors.js';

/**
 * Run a sync cycle.
 *
 * @param {object} input
 * @param {object} input.document   Current configuration document.
 * @param {Array}  input.patch      JSON Patch operations from upstream.
 * @param {object} input.policy     Field authorization config (`writableRoots`).
 * @param {(doc: object) => void} [input.persist] Persistence sink.
 * @param {object} [input.ctx]      Extra context passed to the patch layer.
 * @returns {{ok: true, document: object} | {ok: false, error: Error}}
 */
export function sync({ document, patch, policy, persist, ctx = {} } = {}) {
  const guard = createGuard(policy);

  try {
    if (!Array.isArray(patch)) {
      throw new PatchError('patch must be an array of operations');
    }
    guard.assertPatch(patch);
  } catch (error) {
    return { ok: false, error };
  }

  const result = runAll(document, patch, ctx);
  if (!result.ok) {
    return result;
  }

  if (typeof persist === 'function') {
    persist(result.document);
  }

  return result;
}
