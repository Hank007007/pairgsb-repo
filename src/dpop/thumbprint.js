import { createHash } from 'node:crypto';
import { base64url } from '../util/encoding.js';

const REQUIRED_MEMBERS = {
  RSA: ['e', 'kty', 'n'],
  EC: ['crv', 'kty', 'x', 'y'],
  OKP: ['crv', 'kty', 'x'],
};

/**
 * Return the RFC 7638 canonical JSON serialization of a public JWK.
 *
 * Only the members required by the key type are included, in lexicographic
 * order. Descriptive members such as `kid`, `use`, and `alg` are excluded so
 * they cannot change the thumbprint.
 *
 * @param {object} jwk
 * @returns {string}
 */
function canonicalJwk(jwk) {
  const kty = jwk.kty;
  const required = REQUIRED_MEMBERS[kty];
  if (!required) {
    throw new Error(`unsupported_kty:${String(kty)}`);
  }
  const canonical = {};
  for (const name of required) {
    if (typeof jwk[name] !== 'string') {
      throw new Error(`jwk_missing_member:${name}`);
    }
    canonical[name] = jwk[name];
  }
  return JSON.stringify(canonical);
}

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
  const canonical = canonicalJwk(jwk);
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
