import { createPublicKey, timingSafeEqual, verify as cryptoVerify } from 'node:crypto';
import { base64url, decodeJwt, sha256 } from '../util/encoding.js';
import { AuthError, codes } from '../util/errors.js';
import { jwkThumbprint } from './thumbprint.js';
import { ALLOWED_ALGS, jwkCanVerifyAlg } from '../util/algorithms.js';
import { sameHttpUri } from '../util/uri.js';

const DEFAULT_MAX_AGE_SEC = 300;
const DEFAULT_CLOCK_SKEW_SEC = 60;
const PRIVATE_MEMBERS = ['d', 'p', 'q', 'dp', 'dq', 'qi', 'k'];
const JKT_OR_ATH_PATTERN = /^[A-Za-z0-9_-]{43}$/;

/**
 * The `ath` value a proof should carry for an access token: the unpadded
 * base64url SHA-256 digest of the complete token exactly as presented in
 * the Authorization header (`header.payload.signature`). Hashing only the
 * first two segments would not bind the signature.
 *
 * @param {string} accessToken
 * @returns {string}
 */
function accessTokenHash(accessToken) {
  return base64url(sha256(accessToken));
}

/**
 * Re-encode a raw JOSE ECDSA signature (r || s) as DER.
 *
 * @param {Buffer} raw
 * @param {number} size
 * @returns {Buffer}
 */
function rawEcdsaToDer(raw, size) {
  if (raw.length !== size * 2) {
    throw new Error('bad_ecdsa_signature');
  }
  const encodeInteger = (bytes) => {
    let start = 0;
    while (start < bytes.length - 1 && bytes[start] === 0) start += 1;
    let body = bytes.subarray(start);
    if (body[0] & 0x80) {
      body = Buffer.concat([Buffer.from([0]), body]);
    }
    return Buffer.concat([Buffer.from([0x02, body.length]), body]);
  };
  const r = encodeInteger(raw.subarray(0, size));
  const s = encodeInteger(raw.subarray(size));
  return Buffer.concat([Buffer.from([0x30, r.length + s.length]), r, s]);
}

/**
 * Verify a proof signature with the key embedded in its header.
 *
 * @param {string} alg
 * @param {string} signingInput
 * @param {Buffer} signature
 * @param {import('node:crypto').KeyObject} key
 * @returns {boolean}
 */
function checkSignature(alg, signingInput, signature, key) {
  const digest = alg.endsWith('256') ? 'sha256' : alg.endsWith('384') ? 'sha384' : 'sha512';
  if (alg.startsWith('ES')) {
    const size = alg.endsWith('256') ? 32 : alg.endsWith('384') ? 48 : 66;
    return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), { key, dsaEncoding: 'der' }, rawEcdsaToDer(signature, size));
  }
  const options = alg.startsWith('PS')
    ? { key, padding: 6, saltLength: Number(alg.slice(2)) / 8 }
    : { key };
  return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), options, signature);
}

/**
 * Compare two strings without leaking their contents through timing.
 *
 * @param {string} a
 * @param {string} b
 * @returns {boolean}
 */
function safeEqual(a, b) {
  const left = Buffer.from(a, 'utf8');
  const right = Buffer.from(b, 'utf8');
  if (left.length !== right.length) return false;
  return timingSafeEqual(left, right);
}

/**
 * Verify a DPoP proof.
 *
 * @param {object} options
 * @param {string} options.proof
 * @param {string} options.method
 * @param {string} options.url
 * @param {string} options.accessToken
 * @param {import('./replay.js').ReplayStore} options.replay
 * @param {number} [options.maxAgeSec]
 * @param {number} [options.clockSkewSec]
 * @returns {Promise<{ header: object, payload: object, jwk: object, thumbprint: string }>}
 */
export async function verifyProof({
  proof,
  method,
  url,
  accessToken,
  replay,
  maxAgeSec = DEFAULT_MAX_AGE_SEC,
  clockSkewSec = DEFAULT_CLOCK_SKEW_SEC,
}) {
  let decoded;
  try {
    decoded = decodeJwt(proof);
  } catch {
    throw new AuthError(codes.INVALID_PROOF, 'malformed');
  }
  const { header, payload, signingInput, signature } = decoded;

  if (typeof header.typ !== 'string' || header.typ.toLowerCase() !== 'dpop+jwt') {
    throw new AuthError(codes.INVALID_PROOF, 'typ');
  }
  if (typeof header.alg !== 'string') {
    throw new AuthError(codes.INVALID_PROOF, 'alg');
  }
  if (!ALLOWED_ALGS.includes(header.alg)) {
    throw new AuthError(codes.INVALID_PROOF, 'alg');
  }
  const jwk = header.jwk;
  if (!jwk || typeof jwk !== 'object') {
    throw new AuthError(codes.INVALID_PROOF, 'jwk');
  }
  if (jwk.kty === 'oct') {
    throw new AuthError(codes.INVALID_PROOF, 'symmetric_jwk');
  }
  for (const member of PRIVATE_MEMBERS) {
    if (member in jwk) {
      throw new AuthError(codes.INVALID_PROOF, 'private_key');
    }
  }
  if (!jwkCanVerifyAlg(jwk, header.alg)) {
    throw new AuthError(codes.INVALID_PROOF, 'alg_key_mismatch');
  }

  let key;
  try {
    key = createPublicKey({ key: jwk, format: 'jwk' });
  } catch {
    throw new AuthError(codes.INVALID_PROOF, 'jwk');
  }

  let valid = false;
  try {
    valid = checkSignature(header.alg, signingInput, signature, key);
  } catch {
    throw new AuthError(codes.INVALID_PROOF, 'signature');
  }
  if (!valid) {
    throw new AuthError(codes.INVALID_PROOF, 'signature');
  }

  // htm is compared case-sensitively against the method being served;
  // `get` must not match `GET` (dpop-verification.md 2.4).
  if (typeof payload.htm !== 'string' || payload.htm !== method) {
    throw new AuthError(codes.INVALID_PROOF, 'htm');
  }

  // Exact equality after the shared normalization; prefix/substring and
  // dropped-query comparisons are not acceptable (dpop-verification.md 2.3).
  if (typeof payload.htu !== 'string' || !sameHttpUri(payload.htu, url)) {
    throw new AuthError(codes.INVALID_PROOF, 'htu');
  }

  if (typeof payload.iat !== 'number') {
    throw new AuthError(codes.INVALID_PROOF, 'iat');
  }
  const now = Math.floor(Date.now() / 1000);
  if (payload.iat < now - maxAgeSec || payload.iat > now + clockSkewSec) {
    throw new AuthError(codes.INVALID_PROOF, 'iat');
  }

  if (typeof payload.jti !== 'string' || payload.jti.length === 0) {
    throw new AuthError(codes.INVALID_PROOF, 'jti');
  }

  if (typeof payload.ath !== 'string' || !JKT_OR_ATH_PATTERN.test(payload.ath)) {
    throw new AuthError(codes.INVALID_PROOF, 'ath');
  }
  if (!safeEqual(accessTokenHash(accessToken), payload.ath)) {
    throw new AuthError(codes.INVALID_PROOF, 'ath');
  }

  const thumbprint = jwkThumbprint(jwk);
  const fresh = await replay.consume(thumbprint, payload.jti, payload.iat, maxAgeSec);
  if (!fresh) {
    throw new AuthError(codes.INVALID_PROOF, 'replay');
  }

  return {
    header,
    payload,
    jwk,
    thumbprint,
  };
}
