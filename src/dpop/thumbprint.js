import { createHash } from 'node:crypto';
import { base64url } from '../util/encoding.js';

const REQUIRED_MEMBERS = Object.freeze({
  RSA: ['e', 'kty', 'n'],
  EC: ['crv', 'kty', 'x', 'y'],
  OKP: ['crv', 'kty', 'x'],
});

/**
 * Build the RFC 7638 canonical JSON serialization of a public JWK.
 *
 * Only the members required for the key type are included, and they are
 * emitted in lexicographic name order with no whitespace. Optional or
 * descriptive members (`kid`, `use`, `alg`, `key_ops`, `x5c`, ...) are
 * excluded so they cannot change the digest.
 *
 * @param {object} jwk
 * @returns {string}
 */
export function canonicalJwkJson(jwk) {
  if (!jwk || typeof jwk !== 'object' || Array.isArray(jwk)) {
    throw new TypeError('a JWK object is required');
  }
  const required = REQUIRED_MEMBERS[jwk.kty];
  if (!required) {
    throw new Error(`unsupported_jwk_kty:${String(jwk.kty)}`);
  }
  const canonical = {};
  for (const name of required.slice().sort()) {
    if (typeof jwk[name] !== 'string' || jwk[name].length === 0) {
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
  const canonical = canonicalJwkJson(jwk);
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
