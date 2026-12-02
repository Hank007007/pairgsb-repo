import { deepClone, applyOperation, applyPatch, readAtPath } from './apply.js';
import { parsePointer } from '../pointer/parse.js';
import { PatchError } from '../errors.js';

function deepEqual(left, right) {
  if (Object.is(left, right)) return true;
  if (typeof left !== typeof right) return false;
  if (left === null || right === null) return false;
  if (Array.isArray(left)) {
    if (!Array.isArray(right) || left.length !== right.length) return false;
    return left.every((value, index) => deepEqual(value, right[index]));
  }
  if (typeof left === 'object') {
    if (Array.isArray(right)) return false;
    const leftKeys = Object.keys(left);
    const rightKeys = Object.keys(right);
    if (leftKeys.length !== rightKeys.length) return false;
    return leftKeys.every(
      (key) => Object.prototype.hasOwnProperty.call(right, key) && deepEqual(left[key], right[key]),
    );
  }
  return false;
}

function assertTestMatches(document, op) {
  const segments = parsePointer(op.path);
  const actual = readAtPath(document, segments, op);
  if (!deepEqual(actual, op.value)) {
    throw new PatchError('test operation failed: value does not match', { op: op.op, path: op.path });
  }
}

/**
 * Validate the patch before it is allowed to touch the caller's document.
 *
 * Every op's pointer is parsed, and `test` ops are checked against a snapshot
 * taken when validation starts.
 */
function preflight(document, patch) {
  const snapshot = deepClone(document);
  for (const op of patch) {
    if (op === null || typeof op !== 'object') {
      throw new PatchError('patch operation must be an object');
    }
    parsePointer(op.path);
    if (typeof op.from === 'string') {
      parsePointer(op.from);
    }
    if (op.op === 'test') {
      assertTestMatches(snapshot, op);
    }
  }
}

/**
 * Apply a patch as one transaction.
 *
 * Returns `{ ok: true, document }` on success or `{ ok: false, error }` on
 * failure. See docs/patch-policy.md §7.
 */
export function runAll(document, patch, ctx = {}) {
  if (!Array.isArray(patch)) {
    return { ok: false, error: new PatchError('patch must be an array of operations') };
  }

  try {
    preflight(document, patch);
  } catch (error) {
    return { ok: false, error };
  }

  const result = applyPatch(document, patch, ctx);
  if (!result.ok) {
    return { ok: false, error: result.error };
  }
  return { ok: true, document: result.document };
}

export { applyOperation };
