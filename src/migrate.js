import { CheckpointError, assertNoForbiddenMembers } from './codec/revive.js';

export const CURRENT_FORMAT_VERSION = 2;

function hasOwn(object, key) {
  return Object.prototype.hasOwnProperty.call(object, key);
}

function defineOwnProperty(target, key, value) {
  Object.defineProperty(target, key, {
    value,
    enumerable: true,
    writable: true,
    configurable: true
  });
}

/**
 * Map of `fromVersion` to a function that upgrades the stored body in place
 * for the next version. The functions receive the parsed checkpoint body.
 */
const MIGRATIONS = new Map();

MIGRATIONS.set(1, migrateV1ToV2);

/**
 * v1 stored variable trees under `variables` and did not carry a format
 * version inside the body. v2 uses `root` and an explicit `formatVersion`.
 *
 * Every tagged node is rewritten by `migrateVar`; the tree itself is the one
 * that was just parsed, not a revived copy.
 */
function migrateV1ToV2(body) {
  const out = { ...body };
  if (hasOwn(out, 'variables')) {
    out.root = out.variables;
    delete out.variables;
  }
  if (hasOwn(out, 'root')) {
    out.root = transformTree(out.root, migrateVar);
  }
  return out;
}

/**
 * Walk every node of the tree and apply `transform` to tagged nodes. The
 * transform returns the replacement fields as a plain object, which is
 * merged back onto the original node.
 */
function transformTree(node, transform) {
  if (node === null || typeof node !== 'object') {
    return node;
  }
  if (Array.isArray(node)) {
    for (let i = 0; i < node.length; i += 1) {
      node[i] = transformTree(node[i], transform);
    }
    return node;
  }

  for (const key of Object.keys(node)) {
    defineOwnProperty(node, key, transformTree(node[key], transform));
  }

  if (hasOwn(node, '$t')) {
    const patch = transform(node);
    if (patch) {
      Object.assign(node, patch);
    }
  }
  return node;
}

/**
 * Upgrade a parsed checkpoint body to `CURRENT_FORMAT_VERSION`.
 *
 * Only the in-memory tree is changed; the caller's source text and digest
 * are left untouched.
 */
export function migrate(body, fromVersion) {
  let version = Number.isInteger(fromVersion) ? fromVersion : 1;
  let current = body;

  // Migration operates on the same untrusted stored tree and must uphold
  // format spec 3.3 itself; the restore pipeline validates earlier too.
  assertNoForbiddenMembers(current);

  while (version < CURRENT_FORMAT_VERSION) {
    const step = MIGRATIONS.get(version);
    if (!step) {
      throw new CheckpointError(`no migration from format version ${version}`, { version });
    }
    current = step(current);
    version += 1;
  }

  current.formatVersion = version;
  return current;
}

/**
 * Per-node conversion applied to tagged values. Version 1 stored the payload
 * fields next to `$t` instead of under `v`, so they are folded into `v`.
 */
export function migrateVar(node) {
  if (!node || typeof node !== 'object' || typeof node.$t !== 'string') {
    return null;
  }
  if (hasOwn(node, 'v')) {
    return null;
  }
  const fields = {};
  for (const key of Object.keys(node)) {
    if (key === '$t') continue;
    defineOwnProperty(fields, key, node[key]);
  }
  return { v: fields };
}

export { transformTree };
