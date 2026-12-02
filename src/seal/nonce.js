const NONCE_BYTES = 12;
let counter = 0n;

/**
 * Produces the next payload nonce.
 */
export function nextNonce() {
  const nonce = Buffer.alloc(NONCE_BYTES);
  nonce.writeBigUInt64BE(counter, NONCE_BYTES - 8);
  counter += 1n;
  return nonce;
}

export function nonceLength() {
  return NONCE_BYTES;
}
