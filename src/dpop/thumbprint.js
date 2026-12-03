import { createHash } from 'node:crypto';
import { base64url } from '../util/encoding.js';

/**
 * Compute the thumbprint of a JSON Web Key.
 *
 * @param {object} jwk
 * @returns {string} base64url-encoded SHA-256 digest
 */
export function jwkThumbprint(jwk) {
  if (!jwk || typeof jwk !== 'object') {
    throw new TypeError('a JWK object is required');
  }
  const members = {};
  for (const [name, value] of Object.entries(jwk)) {
    if (value === undefined) continue;
    members[name] = value;
  }
  const canonical = JSON.stringify(members);
  return base64url(createHash('sha256').update(canonical, 'utf8').digest());
}

/**
 * Compute the thumbprint of a KeyObject's public half.
 *
 * @param {import('node:crypto').KeyObject} key
 * @returns {string}
 */
export function keyThumbprint(key) {
  return jwkThumbprint(key.export({ format: 'jwk' }));
}
