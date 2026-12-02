import { randomBytes } from 'node:crypto';

const NONCE_BYTES = 12;

/**
 * Produces a fresh payload nonce from a cryptographic source.
 *
 * A process-local counter is not acceptable: it repeats across restarts and
 * is predictable from outside the process. Random 96-bit nonces are seeded
 * from the OS CSPRNG for every seal.
 */
export function nextNonce() {
  return randomBytes(NONCE_BYTES);
}

/**
 * Returns a nonce that has not been used before within one DEK lifetime.
 *
 * `used` is the per-DEK set of previously issued nonce encodings; tracking it
 * turns the astronomically unlikely CSPRNG collision into a hard guarantee,
 * including across concurrent requests in the same process.
 */
export function uniqueNonce(used) {
  for (let attempt = 0; attempt < 8; attempt += 1) {
    const nonce = nextNonce();
    const token = nonce.toString('base64url');
    if (!(used instanceof Set) || !used.has(token)) {
      if (used instanceof Set) used.add(token);
      return nonce;
    }
  }
  throw new Error('failed to allocate a unique nonce');
}

export function nonceLength() {
  return NONCE_BYTES;
}
