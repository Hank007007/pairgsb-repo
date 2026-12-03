import { computeDigest, digestOf } from './digest.js';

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
 * Instantiate the value described by a tag node.
 *
 * A tag node is `{ "$t": "<tag>", "v": <payload> }`. The tag is resolved to a
 * constructor through the registry, then the node's properties are merged
 * onto the fresh instance so the stored representation travels with it.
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
    const Ctor = registry.resolve(tag.toLowerCase());
    const payload = hasOwn(node, 'v') ? reviveValue(node.v, registry) : undefined;
    const instance = new Ctor(payload);

    const props = {};
    for (const key of Object.keys(node)) {
      Object.defineProperty(props, key, {
        value: reviveValue(node[key], registry),
        enumerable: true,
        writable: true,
        configurable: true
      });
    }
    mergeProps(props, instance);
    return instance;
  }

  const out = {};
  for (const key of Object.keys(node)) {
    out[key] = reviveValue(node[key], registry);
  }
  return out;
}

/**
 * Copy the tagged node's properties onto the freshly constructed instance.
 */
function mergeProps(props, target) {
  for (const k in props) {
    target[k] = props[k];
  }
}

/**
 * Revive a whole checkpoint body. The body shape is:
 *   { formatVersion, meta?, digest?, root: <value tree> }
 *
 * The digest is recomputed from the revived value tree and compared with the
 * stored digest. A mismatch produces a `digest` report entry.
 */
export function reviveCheckpoint(body, registry, options = {}) {
  const report = {
    formatVersion:
      options.formatVersion !== undefined ? options.formatVersion : body.formatVersion,
    digest: { stored: digestOf(body.digest), computed: null, ok: false },
    migrated: Boolean(options.migrated)
  };

  if (!hasOwn(body, 'root')) {
    throw new CheckpointError('checkpoint body has no root');
  }

  const revived = reviveValue(body.root, registry);

  report.digest.computed = computeDigest(revived);
  report.digest.stored = digestOf(body.digest);
  report.digest.ok =
    report.digest.stored !== null && report.digest.stored === report.digest.computed;

  return { value: revived, report };
}
