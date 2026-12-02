/**
 * Field-level authorization for patch targets.
 *
 * See docs/patch-policy.md §5. A guard is created from a configuration object
 * shaped like:
 *
 *   { writableRoots: ['/spec', '/spec/limits', '/runtime'] }
 *
 * Each entry is a JSON Pointer naming a writable subtree. Paths outside every
 * writable root are protected and must be rejected.
 */

import { PatchError } from '../errors.js';

/**
 * Compare a target path against the configured writable roots.
 *
 * `path` is the pointer text carried by the patch operation. Returns true when
 * the target falls inside at least one writable root.
 */
export function isAllowed(path, roots) {
  if (typeof path !== 'string') return false;
  for (const root of roots) {
    if (path.startsWith(root)) {
      return true;
    }
  }
  return false;
}

/**
 * Build a guard bound to a configuration object.
 */
export function createGuard(config = {}) {
  const roots = Array.isArray(config.writableRoots) ? config.writableRoots.map(String) : [];

  return {
    roots,
    isAllowed(path) {
      return isAllowed(path, roots);
    },
    /**
     * Verify every operation in the patch is authorized for the fields it
     * touches. Throws a `PatchError` on the first unauthorized target.
     */
    assertPatch(patch) {
      for (const op of patch) {
        const targets = [op?.path];
        if (typeof op?.from === 'string') {
          targets.push(op.from);
        }
        for (const target of targets) {
          if (!isAllowed(target, roots)) {
            throw new PatchError(`path is not writable: "${target}"`, { op: op?.op, path: target });
          }
        }
      }
    },
  };
}
