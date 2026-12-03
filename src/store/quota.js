/**
 * Checkpoint restore quotas.
 *
 * The checkpoint format specification (docs/restore-policy.md §2) requires the
 * node count, nesting depth and encoded byte budget of a checkpoint to be
 * bounded before any value is revived.
 */

export const DEFAULT_LIMITS = Object.freeze({
  maxNodes: 4096,
  maxDepth: 24,
  maxBytes: 1048576
});

export class QuotaError extends Error {
  constructor(message, details = {}) {
    super(message);
    this.name = 'QuotaError';
    this.details = details;
  }
}

/**
 * Number of UTF-8 bytes in the encoded form of `node`.
 */
export function encodedSize(node) {
  return Buffer.byteLength(JSON.stringify(node), 'utf8');
}

/**
 * Visit every node of a value tree in depth-first pre-order.
 *
 * `visit(node, depth)` is invoked once per node. The root has depth 0. Only
 * plain objects and arrays are descended into.
 */
export function walk(root, visit) {
  const stack = [{ node: root, depth: 0 }];
  while (stack.length > 0) {
    const { node, depth } = stack.pop();
    visit(node, depth);
    if (node !== null && typeof node === 'object') {
      const children = Array.isArray(node) ? node : Object.values(node);
      for (let i = children.length - 1; i >= 0; i -= 1) {
        stack.push({ node: children[i], depth: depth + 1 });
      }
    }
  }
}

/**
 * Validate a single node against the limits.
 *
 * `limits.depth` is the depth at which the node was reached (defaults to 0),
 * `limits.maxDepth` the deepest allowed level and `limits.maxBytes` the
 * encoded-size budget of the node.
 */
export function check(node, limits = DEFAULT_LIMITS) {
  const depth = Number.isInteger(limits.depth) ? limits.depth : 0;
  const maxDepth = Number.isInteger(limits.maxDepth) ? limits.maxDepth : DEFAULT_LIMITS.maxDepth;
  const maxBytes = Number.isInteger(limits.maxBytes) ? limits.maxBytes : DEFAULT_LIMITS.maxBytes;

  if (depth > maxDepth) {
    throw new QuotaError('checkpoint nesting depth exceeded', { depth, maxDepth });
  }

  const size = encodedSize(node);
  if (size > maxBytes) {
    throw new QuotaError('checkpoint byte budget exceeded', { size, maxBytes });
  }
  return size;
}
