import { toBuffer } from '../util/bytes.js';

const MAX_PLAINTEXT_BYTES = 64 * 1024;

export function assertPlaintext(plaintext) {
  if (plaintext === undefined || plaintext === null) {
    throw new TypeError('plaintext is required');
  }
}

export function validatePayload(plaintext) {
  const buffer = toBuffer(plaintext, 'plaintext');
  if (buffer.length === 0) {
    throw new TypeError('plaintext must not be empty');
  }
  if (buffer.length > MAX_PLAINTEXT_BYTES) {
    throw new RangeError(`plaintext exceeds ${MAX_PLAINTEXT_BYTES} bytes`);
  }
  return buffer;
}

export function maxPlaintextBytes() {
  return MAX_PLAINTEXT_BYTES;
}
