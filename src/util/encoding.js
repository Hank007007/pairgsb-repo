import { createHash } from 'node:crypto';

/**
 * Encode a buffer as base64url without padding.
 *
 * @param {Buffer|Uint8Array|string} value
 * @returns {string}
 */
export function base64url(value) {
  const buf = Buffer.isBuffer(value) ? value : Buffer.from(value);
  return buf.toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

/**
 * Decode a base64url string without padding.
 *
 * @param {string} value
 * @returns {Buffer}
 */
export function fromBase64url(value) {
  const padded = value.replace(/-/g, '+').replace(/_/g, '/');
  const pad = padded.length % 4 === 0 ? '' : '='.repeat(4 - (padded.length % 4));
  return Buffer.from(padded + pad, 'base64');
}

/**
 * Decode a JWT into its parts without verifying anything.
 *
 * @param {string} token
 * @returns {{ header: object, payload: object, signingInput: string, signature: Buffer }}
 */
export function decodeJwt(token) {
  if (typeof token !== 'string') {
    throw new TypeError('token must be a string');
  }
  const parts = token.split('.');
  if (parts.length !== 3) {
    throw new Error('malformed_jwt');
  }
  const [encodedHeader, encodedPayload, encodedSignature] = parts;
  let header;
  let payload;
  try {
    header = JSON.parse(fromBase64url(encodedHeader).toString('utf8'));
    payload = JSON.parse(fromBase64url(encodedPayload).toString('utf8'));
  } catch {
    throw new Error('malformed_jwt');
  }
  if (header === null || typeof header !== 'object' || Array.isArray(header)) {
    throw new Error('malformed_jwt');
  }
  if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) {
    throw new Error('malformed_jwt');
  }
  return {
    header,
    payload,
    signingInput: `${encodedHeader}.${encodedPayload}`,
    signature: fromBase64url(encodedSignature),
  };
}

/**
 * SHA-256 digest of a UTF-8 string, as a Buffer.
 *
 * @param {string} value
 * @returns {Buffer}
 */
export function sha256(value) {
  return createHash('sha256').update(value, 'utf8').digest();
}
