import { createHash } from 'node:crypto';

/**
 * Produce the canonical JSON text for a checkpoint value tree.
 *
 * The digest is shared by the writer (when a checkpoint is stored) and by the
 * restore path, so both sides must agree on the exact text.
 */
export function canonical(value) {
  if (value === null || typeof value !== 'object') {
    return JSON.stringify(value);
  }

  if (Array.isArray(value)) {
    return JSON.stringify(value);
  }

  const keys = Object.keys(value).sort();
  const sorted = {};
  for (const key of keys) {
    sorted[key] = value[key];
  }
  return JSON.stringify(sorted);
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
