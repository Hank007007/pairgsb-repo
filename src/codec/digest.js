import { createHash } from 'node:crypto';

/**
 * Produce the canonical JSON text for a checkpoint value tree.
 *
 * The digest is shared by the writer (when a checkpoint is stored) and by the
 * restore path, so both sides must agree on the exact text.
 *
 * Canonicalisation follows docs/checkpoint-format.md §5.1: every object at
 * every level has its keys sorted, arrays keep element order, and scalars are
 * emitted as JSON. The result depends only on the tree's content, never on
 * the insertion order of object keys or on runtime types produced later.
 */
export function canonical(value) {
  return canonicalize(value);
}

function canonicalize(value) {
  if (value === null) {
    return 'null';
  }

  const type = typeof value;
  if (type === 'string') {
    return JSON.stringify(value);
  }
  if (type === 'number' || type === 'boolean') {
    return JSON.stringify(value);
  }
  if (type === 'undefined' || type === 'function' || type === 'symbol') {
    return 'null';
  }
  if (type === 'bigint') {
    throw new TypeError('bigint is not a valid JSON scalar');
  }

  if (Array.isArray(value)) {
    const parts = [];
    for (const item of value) {
      parts.push(canonicalize(item));
    }
    return `[${parts.join(',')}]`;
  }

  const keys = Object.keys(value).sort();
  const parts = [];
  for (const key of keys) {
    parts.push(`${JSON.stringify(key)}:${canonicalize(value[key])}`);
  }
  return `{${parts.join(',')}}`;
}

/**
 * Digest of a value tree, hex encoded.
 */
export function computeDigest(value) {
  return createHash('sha256').update(canonical(value), 'utf8').digest('hex');
}

/**
 * Normalise a digest field for comparison. Accepts either a bare hex digest
 * or an object of the form `{ algorithm, value }`.
 */
export function digestOf(field) {
  if (field && typeof field === 'object' && !Array.isArray(field)) {
    return typeof field.value === 'string' ? field.value : null;
  }
  return typeof field === 'string' ? field : null;
}
