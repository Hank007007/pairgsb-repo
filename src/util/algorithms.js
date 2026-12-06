/**
 * Shared JOSE algorithm rules for access tokens (token-validation.md 2.1,
 * 5.1) and DPoP proofs (dpop-verification.md 2.1).
 *
 * Only asymmetric signature algorithms are ever accepted: the authorization
 * server publishes public keys, so symmetric (HMAC) algorithms must never be
 * verified against JWKS material.
 */

export const ALLOWED_ALGS = Object.freeze([
  'RS256', 'RS384', 'RS512',
  'PS256', 'PS384', 'PS512',
  'ES256', 'ES384', 'ES512',
]);

export const EC_CURVE_BY_ALG = Object.freeze({
  ES256: 'P-256',
  ES384: 'P-384',
  ES512: 'P-521',
});

const SUPPORTED_EC_CURVES = Object.freeze(['P-256', 'P-384', 'P-521']);

/**
 * @param {unknown} alg
 * @returns {boolean}
 */
export function isAllowedAlg(alg) {
  return typeof alg === 'string' && ALLOWED_ALGS.includes(alg);
}

/**
 * Key family an algorithm belongs to.
 *
 * @param {string} alg
 * @returns {'RSA'|'EC'}
 */
export function algFamily(alg) {
  return alg.startsWith('ES') ? 'EC' : 'RSA';
}

/**
 * Hash/strength tier encoded by the trailing bits of an algorithm name.
 *
 * @param {string} alg
 * @returns {number}
 */
export function algStrength(alg) {
  return Number(alg.slice(2));
}

/**
 * Whether a JWK published in the key set is usable for signature verification
 * (token-validation.md 5.1). Keys marked `use: "enc"` are excluded, as are
 * symmetric keys and key types/curves outside the supported set.
 *
 * @param {object} jwk
 * @returns {boolean}
 */
export function isUsableSigningKey(jwk) {
  if (!jwk || typeof jwk !== 'object' || Array.isArray(jwk)) {
    return false;
  }
  if (jwk.use === 'enc' || jwk.kty === 'oct') {
    return false;
  }
  if (jwk.kty === 'RSA') {
    return typeof jwk.alg === 'string'
      && isAllowedAlg(jwk.alg)
      && algFamily(jwk.alg) === 'RSA';
  }
  if (jwk.kty === 'EC') {
    if (!SUPPORTED_EC_CURVES.includes(jwk.crv)) {
      return false;
    }
    if (jwk.alg !== undefined) {
      return typeof jwk.alg === 'string'
        && isAllowedAlg(jwk.alg)
        && algFamily(jwk.alg) === 'EC'
        && EC_CURVE_BY_ALG[jwk.alg] === jwk.crv;
    }
    return true;
  }
  return false;
}

/**
 * Whether a key can verify a token/proof declaring `headerAlg`.
 *
 * The key family and EC curve must match. For RSA keys the algorithm
 * associated with the key must be at least as strong as the declared one
 * (token-validation.md 2.1).
 *
 * @param {object} jwk
 * @param {string} headerAlg
 * @returns {boolean}
 */
export function jwkCanVerifyAlg(jwk, headerAlg) {
  if (!isAllowedAlg(headerAlg) || !jwk || typeof jwk !== 'object') {
    return false;
  }
  if (jwk.kty === 'EC') {
    return algFamily(headerAlg) === 'EC' && EC_CURVE_BY_ALG[headerAlg] === jwk.crv;
  }
  if (jwk.kty === 'RSA' && algFamily(headerAlg) === 'RSA') {
    if (typeof jwk.alg === 'string' && isAllowedAlg(jwk.alg) && algFamily(jwk.alg) === 'RSA') {
      return algStrength(jwk.alg) >= algStrength(headerAlg);
    }
    return true;
  }
  return false;
}

/**
 * Resolve the algorithm that must actually be used to verify a signature.
 * The algorithm is never taken from the token header blindly: the key's
 * associated algorithm wins when it is stronger than the declared one.
 *
 * @param {object} jwk
 * @param {string} headerAlg
 * @returns {string}
 * @throws {Error} when the key cannot verify the declared algorithm
 */
export function resolveVerificationAlg(jwk, headerAlg) {
  if (!jwkCanVerifyAlg(jwk, headerAlg)) {
    throw new Error('alg_key_mismatch');
  }
  if (
    typeof jwk.alg === 'string'
    && isAllowedAlg(jwk.alg)
    && algFamily(jwk.alg) === algFamily(headerAlg)
    && algStrength(jwk.alg) > algStrength(headerAlg)
  ) {
    return jwk.alg;
  }
  return headerAlg;
}
