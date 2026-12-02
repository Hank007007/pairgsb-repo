import { parsePointer, segmentToIndex } from '../pointer/parse.js';
import { PatchError } from '../errors.js';

/**
 * Produce an independent copy of `value`.
 */
export function deepClone(value) {
  if (typeof structuredClone === 'function') {
    return structuredClone(value);
  }
  return JSON.parse(JSON.stringify(value));
}

function isObject(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function hasOwn(target, key) {
  return Object.prototype.hasOwnProperty.call(target, key);
}

function segmentsEqualPrefix(prefix, full) {
  if (prefix.length > full.length) return false;
  for (let i = 0; i < prefix.length; i += 1) {
    if (prefix[i] !== full[i]) return false;
  }
  return true;
}

function fail(message, op, path) {
  throw new PatchError(message, { op: op?.op, path: path ?? op?.path });
}

/**
 * Read the value addressed by `segments`, starting at `doc`.
 */
export function readAtPath(doc, segments, op) {
  let current = doc;
  for (const segment of segments) {
    if (Array.isArray(current)) {
      const index = segmentToIndex(segment);
      if (index >= current.length) {
        fail(`array index ${index} is out of bounds`, op);
      }
      current = current[index];
    } else if (isObject(current)) {
      if (!hasOwn(current, segment)) {
        fail(`path segment "${segment}" does not exist`, op);
      }
      current = current[segment];
    } else {
      fail(`cannot descend into a non-container at "${segment}"`, op);
    }
  }
  return current;
}

function resolveParent(doc, segments, op) {
  const parent = readAtPath(doc, segments.slice(0, -1), op);
  const key = segments[segments.length - 1];
  if (!Array.isArray(parent) && !isObject(parent)) {
    fail('parent location is not an object or an array', op);
  }
  return { parent, key };
}

function applyAdd(doc, op) {
  const segments = parsePointer(op.path);
  if (!hasOwn(op, 'value')) {
    fail('add operation requires a value', op);
  }
  if (segments.length === 0) {
    return op.value;
  }
  const { parent, key } = resolveParent(doc, segments, op);
  if (Array.isArray(parent)) {
    const index = segmentToIndex(key);
    if (index > parent.length) {
      fail(`array index ${index} is out of bounds`, op);
    }
    parent.splice(index, 0, op.value);
    return doc;
  }
  parent[key] = op.value;
  return doc;
}

function applyRemove(doc, op) {
  const segments = parsePointer(op.path);
  if (segments.length === 0) {
    return undefined;
  }
  const { parent, key } = resolveParent(doc, segments, op);
  if (Array.isArray(parent)) {
    const index = segmentToIndex(key);
    if (index >= parent.length) {
      fail(`array index ${index} is out of bounds`, op);
    }
    parent.splice(index, 1);
    return doc;
  }
  if (!hasOwn(parent, key)) {
    fail(`path segment "${key}" does not exist`, op);
  }
  delete parent[key];
  return doc;
}

function applyReplace(doc, op) {
  const segments = parsePointer(op.path);
  if (!hasOwn(op, 'value')) {
    fail('replace operation requires a value', op);
  }
  if (segments.length === 0) {
    return op.value;
  }
  const { parent, key } = resolveParent(doc, segments, op);
  if (Array.isArray(parent)) {
    const index = segmentToIndex(key);
    if (index >= parent.length) {
      fail(`array index ${index} is out of bounds`, op);
    }
    parent[index] = op.value;
    return doc;
  }
  if (!hasOwn(parent, key)) {
    fail(`path segment "${key}" does not exist`, op);
  }
  parent[key] = op.value;
  return doc;
}

function applyMove(doc, op) {
  if (typeof op.from !== 'string') {
    fail('move operation requires a from path', op);
  }
  const fromSegments = parsePointer(op.from);
  const pathSegments = parsePointer(op.path);
  if (segmentsEqualPrefix(fromSegments, pathSegments)) {
    fail('a value cannot be moved into itself or one of its descendants', op);
  }
  const value = readAtPath(doc, fromSegments, op);
  const withoutSource = applyRemove(doc, { ...op, path: op.from });
  return applyAdd(withoutSource, { ...op, value });
}

function shallowClone(value) {
  if (Array.isArray(value)) return value.slice();
  if (isObject(value)) return { ...value };
  return value;
}

function applyCopy(doc, op) {
  if (typeof op.from !== 'string') {
    fail('copy operation requires a from path', op);
  }
  const fromSegments = parsePointer(op.from);
  const pathSegments = parsePointer(op.path);
  if (segmentsEqualPrefix(fromSegments, pathSegments)) {
    fail('a value cannot be copied into itself or one of its descendants', op);
  }
  const value = readAtPath(doc, fromSegments, op);
  return applyAdd(doc, { ...op, value: shallowClone(value) });
}

function applyTest(doc, _op) {
  return doc;
}

/**
 * Apply a single JSON Patch operation to `doc`.
 *
 * Returns the resulting document root (which may be a fresh value when the
 * operation targets the root itself).
 */
export function applyOperation(doc, op) {
  if (op === null || typeof op !== 'object') {
    throw new PatchError('patch operation must be an object');
  }
  if (typeof op.op !== 'string') {
    throw new PatchError('patch operation requires an "op" name');
  }
  switch (op.op) {
    case 'add':
      return applyAdd(doc, op);
    case 'remove':
      return applyRemove(doc, op);
    case 'replace':
      return applyReplace(doc, op);
    case 'move':
      return applyMove(doc, op);
    case 'copy':
      return applyCopy(doc, op);
    case 'test':
      return applyTest(doc, op);
    default:
      throw new PatchError(`unsupported patch operation: "${op.op}"`, { op: op.op });
  }
}

/**
 * Apply a whole patch to a working document.
 *
 * The caller owns `doc`; operations are applied in order and the document is
 * modified in place where possible. Transactional semantics live in
 * `atomic.js`.
 */
export function applyPatch(doc, patch, _ctx = {}) {
  try {
    if (!Array.isArray(patch)) {
      throw new PatchError('patch must be an array of operations');
    }
    let root = doc;
    for (const op of patch) {
      root = applyOperation(root, op);
    }
    return { ok: true, document: root };
  } catch (error) {
    return { ok: false, error };
  }
}
