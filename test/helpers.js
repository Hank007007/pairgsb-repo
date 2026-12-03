import { computeDigest } from '../src/codec/digest.js';

/**
 * Attach a digest to a checkpoint body, the way the writer does before it
 * stores the document.
 */
export function stamp(body) {
  const root = body.root ?? body.variables;
  return { ...body, digest: computeDigest(root) };
}
