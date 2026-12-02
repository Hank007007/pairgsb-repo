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

import { parsePointer } from '../pointer/parse.js';
import { PatchError } from '../errors.js';

/**
 * Compare a target path against the configured writable roots (§5.2, §5.4).
 *
 * Comparison runs on the decoded segment sequences, never on the raw pointer
 * text: a segment containing a decoded `/` (from `~1`) stays one segment, and
 * `specXxx` does not match the `spec` root. A pointer that fails to parse is
 * treated as not writable. Returns true when the target falls inside at least
 * one writable root.
 */
export function isAllowed(path, roots) {
  if (typeof path !== 'string') return false;
  let targetSegments;
  try {
    targetSegments = parsePointer(path);
  } catch {
    return false;
  }
  for (const root of roots) {
    if (typeof root !== 'string') continue;
    let rootSegments;
    try {
      rootSegments = parsePointer(root);
    } catch {
      continue;
    }
    if (rootSegments.length > targetSegments.length) continue;
    if (rootSegments.every((segment, i) => segment === targetSegments[i])) {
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
