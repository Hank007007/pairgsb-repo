/**
 * Structural validation and tag revival for checkpoint value trees.
 *
 * Normative rules: docs/checkpoint-format.md section 3.3 (own properties
 * only; `__proto__`, `constructor` and `prototype` are forbidden at every
 * depth) and section 4 (exact, case-sensitive tag resolution). The restore
 * pipeline in src/store/restore.js runs validation and the digest check over
 * the stored tree before migration and revival.
 */

export class CheckpointError extends Error {
  constructor(message, details = {}) {
    super(message);
    this.name = 'CheckpointError';
    this.details = details;
  }
}

function hasOwn(object, key) {
  return Object.prototype.hasOwnProperty.call(object, key);
}

/**
 * Member names that are never valid checkpoint content (format spec 3.3).
 * They are rejected at any depth of the stored document.
 */
export const FORBIDDEN_MEMBER_NAMES = Object.freeze(['__proto__', 'constructor', 'prototype']);
const FORBIDDEN_MEMBER_SET = new Set(FORBIDDEN_MEMBER_NAMES);

/**
 * Define an own enumerable data property. Unlike assignment this never
 * invokes an accessor inherited from the target's prototype, so a key such
 * as `__proto__` cannot redirect the object's prototype while reviving.
 */
function defineOwnProperty(target, key, value) {
  Object.defineProperty(target, key, {
    value,
    enumerable: true,
    writable: true,
    configurable: true
  });
}

/**
 * Walk a parsed JSON document and reject the first own member whose name is
 * forbidden by format spec 3.3. Only own string keys are inspected because
 * inherited properties are not part of a JSON document.
 *
 * The traversal is iterative and cycle-safe so a caller-supplied parsed value
 * cannot make it recurse forever. It never mutates the tree.
 *
 * @param {unknown} root parsed document or value tree
 * @param {{ rootPath?: string }} [options]
 */
export function assertNoForbiddenMembers(root, { rootPath = '$' } = {}) {
  const stack = [{ node: root, path: rootPath }];
  const visited = new WeakSet();

  while (stack.length > 0) {
    const { node, path } = stack.pop();
    if (node === null || typeof node !== 'object') {
      continue;
    }
    if (visited.has(node)) {
      continue;
    }
    visited.add(node);

    const keys = Object.keys(node);
    for (const key of keys) {
      if (FORBIDDEN_MEMBER_SET.has(key)) {
        throw new CheckpointError(`forbidden checkpoint member "${key}" at ${path}`, {
          member: key,
          path: `${path}.${key}`
        });
      }
    }

    if (Array.isArray(node)) {
      for (let index = node.length - 1; index >= 0; index -= 1) {
        stack.push({ node: node[index], path: `${path}[${index}]` });
      }
    } else {
      for (let index = keys.length - 1; index >= 0; index -= 1) {
        const key = keys[index];
        stack.push({ node: node[key], path: `${path}.${key}` });
      }
    }
  }
}

/**
 * Instantiate the value described by a tag node.
 *
 * A tag node is `{ "$t": "<tag>", "v": <payload> }`. The tag is resolved to a
 * constructor through the registry using the name exactly as written, then
 * the node's own members are transferred onto the fresh instance so the
 * stored representation travels with it.
 */
export function reviveValue(node, registry) {
  if (node === null || typeof node !== 'object') {
    return node;
  }
  if (Array.isArray(node)) {
    return node.map((item) => reviveValue(item, registry));
  }

  if (hasOwn(node, '$t')) {
    const tag = node.$t;
    if (typeof tag !== 'string') {
      throw new CheckpointError('$t must be a string', { tag });
    }
    const Ctor = registry.resolve(tag);
    const payload = hasOwn(node, 'v') ? reviveValue(node.v, registry) : undefined;
    const instance = new Ctor(payload);

    for (const key of Object.keys(node)) {
      defineOwnProperty(instance, key, reviveValue(node[key], registry));
    }
    return instance;
  }

  const out = {};
  for (const key of Object.keys(node)) {
    defineOwnProperty(out, key, reviveValue(node[key], registry));
  }
  return out;
}

/**
 * Revive a whole checkpoint body:
 *   { formatVersion, meta?, digest?, root: <value tree> }
 *
 * This is the final pipeline stage. Quota enforcement, forbidden-member
 * rejection and digest verification are performed by `restoreCheckpoint`
 * over the stored tree before migration; calling this directly still runs
 * the forbidden-member check on `body.root`.
 */
export function reviveCheckpoint(body, registry, options = {}) {
  if (body === null || typeof body !== 'object' || Array.isArray(body)) {
    throw new CheckpointError('checkpoint body must be an object');
  }
  if (!hasOwn(body, 'root')) {
    throw new CheckpointError('checkpoint body has no root');
  }

  assertNoForbiddenMembers(body.root, { rootPath: 'root' });

  const value = reviveValue(body.root, registry);

  return {
    value,
    report: {
      formatVersion:
        options.formatVersion !== undefined ? options.formatVersion : body.formatVersion,
      migrated: Boolean(options.migrated)
    }
  };
}
