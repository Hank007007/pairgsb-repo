import { createPublicKey, timingSafeEqual, verify as cryptoVerify } from 'node:crypto';
import { decodeJwt, fromBase64url, sha256 } from '../util/encoding.js';
import { AuthError, codes } from '../util/errors.js';
import { jwkThumbprint } from './thumbprint.js';

const DEFAULT_MAX_AGE_SEC = 300;
const DEFAULT_CLOCK_SKEW_SEC = 60;
const PRIVATE_MEMBERS = ['d', 'p', 'q', 'dp', 'dq', 'qi', 'k'];

/**
 * The `ath` value a proof should carry for an access token.
 *
 * @param {string} accessToken
 * @returns {Buffer}
 */
function accessTokenHash(accessToken) {
  const [header, payload] = accessToken.split('.');
  return sha256(`${header}.${payload}`);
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
  if (alg.startsWith('HS')) {
    return false;
  }
  const digest = alg.endsWith('256') ? 'sha256' : alg.endsWith('384') ? 'sha384' : 'sha512';
  if (alg.startsWith('ES')) {
    const size = alg.endsWith('256') ? 32 : alg.endsWith('384') ? 48 : 66;
    return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), { key, dsaEncoding: 'der' }, rawEcdsaToDer(signature, size));
  }
  return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), { key }, signature);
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
  const jwk = header.jwk;
  if (!jwk || typeof jwk !== 'object') {
    throw new AuthError(codes.INVALID_PROOF, 'jwk');
  }
  for (const member of PRIVATE_MEMBERS) {
    if (member in jwk) {
      throw new AuthError(codes.INVALID_PROOF, 'private_key');
    }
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

  if (typeof payload.htm !== 'string' || payload.htm.toLowerCase() !== method.toLowerCase()) {
    throw new AuthError(codes.INVALID_PROOF, 'htm');
  }

  if (typeof payload.htu !== 'string' || !payload.htu.startsWith(url)) {
    throw new AuthError(codes.INVALID_PROOF, 'htu');
  }

  if (typeof payload.iat !== 'number') {
    throw new AuthError(codes.INVALID_PROOF, 'iat');
  }
  const now = Math.floor(Date.now() / 1000);
  if (payload.iat < now - maxAgeSec) {
    throw new AuthError(codes.INVALID_PROOF, 'iat');
  }

  if (typeof payload.jti !== 'string' || payload.jti.length === 0) {
    throw new AuthError(codes.INVALID_PROOF, 'jti');
  }

  if (typeof payload.ath !== 'string' || !/^[A-Za-z0-9_-]+$/.test(payload.ath)) {
    throw new AuthError(codes.INVALID_PROOF, 'ath');
  }
  const expectedAth = accessTokenHash(accessToken);
  let presentedAth;
  try {
    presentedAth = fromBase64url(payload.ath);
  } catch {
    throw new AuthError(codes.INVALID_PROOF, 'ath');
  }
  if (!safeEqual(expectedAth.toString('hex'), presentedAth.toString('hex'))) {
    throw new AuthError(codes.INVALID_PROOF, 'ath');
  }

  const fresh = await replay.consume(payload.jti, payload.iat);
  if (!fresh) {
    throw new AuthError(codes.INVALID_PROOF, 'replay');
  }

  return {
    header,
    payload,
    jwk,
    thumbprint: jwkThumbprint(jwk),
  };
}
