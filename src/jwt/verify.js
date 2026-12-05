import { verify as cryptoVerify } from 'node:crypto';
import { decodeJwt } from '../util/encoding.js';
import { AuthError, codes } from '../util/errors.js';
import { ALLOWED_ALGS } from './jwks.js';

const DEFAULT_LEEWAY_SEC = 60;
const JKT_PATTERN = /^[A-Za-z0-9_-]{43}$/;

/**
 * Re-encode a raw JOSE ECDSA signature (r || s) as the DER sequence that
 * node:crypto expects.
 *
 * @param {Buffer} raw
 * @param {number} size byte length of each integer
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
 * Verify a detached signature over a JWT signing input.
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
    const der = rawEcdsaToDer(signature, size);
    return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), { key, dsaEncoding: 'der' }, der);
  }
  const options = alg.startsWith('PS')
    ? { key, padding: 6, saltLength: Number(alg.slice(2)) / 8 } // RSA_PKCS1_PSS_PADDING
    : { key };
  return cryptoVerify(digest, Buffer.from(signingInput, 'utf8'), options, signature);
}

/**
 * Turn a scope claim into the set of granted scopes.
 *
 * @param {unknown} scope
 * @returns {Set<string>}
 */
export function parseScope(scope) {
  if (typeof scope === 'string') {
    return new Set(scope.split(' ').filter(Boolean));
  }
  if (Array.isArray(scope)) {
    return new Set(scope.filter((entry) => typeof entry === 'string'));
  }
  return new Set();
}

/**
 * Verify an access token.
 *
 * @param {object} options
 * @param {string} options.token
 * @param {string} options.issuer
 * @param {string} options.audience
 * @param {string[]} [options.scope]
 * @param {import('./jwks.js').JwksClient} options.jwks
 * @param {number} [options.leewaySec]
 * @returns {Promise<{ header: object, payload: object }>}
 */
export async function verifyAccessToken({
  token,
  issuer,
  audience,
  scope = [],
  jwks,
  leewaySec = DEFAULT_LEEWAY_SEC,
}) {
  let decoded;
  try {
    decoded = decodeJwt(token);
  } catch {
    throw new AuthError(codes.INVALID_TOKEN, 'malformed');
  }
  const { header, payload, signingInput, signature } = decoded;

  if (typeof header.alg !== 'string') {
    throw new AuthError(codes.INVALID_TOKEN, 'missing_alg');
  }
  if (!ALLOWED_ALGS.includes(header.alg)) {
    throw new AuthError(codes.INVALID_TOKEN, 'alg_not_allowed');
  }
  if (header.typ !== undefined && header.typ !== 'JWT' && header.typ !== 'at+jwt') {
    throw new AuthError(codes.INVALID_TOKEN, 'typ');
  }

  const { key, alg } = await jwks.getKey(header);

  let valid = false;
  try {
    valid = checkSignature(alg, signingInput, signature, key);
  } catch {
    throw new AuthError(codes.INVALID_TOKEN, 'signature');
  }
  if (!valid) {
    throw new AuthError(codes.INVALID_TOKEN, 'signature');
  }

  const now = Math.floor(Date.now() / 1000);
  if (typeof payload.exp !== 'number' || payload.exp <= now - leewaySec) {
    throw new AuthError(codes.INVALID_TOKEN, 'expired');
  }
  if (typeof payload.nbf === 'number' && payload.nbf > now + leewaySec) {
    throw new AuthError(codes.INVALID_TOKEN, 'not_yet_valid');
  }
  if (typeof payload.iat === 'number' && payload.iat > now + leewaySec) {
    throw new AuthError(codes.INVALID_TOKEN, 'iat');
  }

  if (payload.iss !== issuer) {
    throw new AuthError(codes.INVALID_TOKEN, 'issuer');
  }

  const audiences = Array.isArray(payload.aud) ? payload.aud : [payload.aud];
  if (!audiences.includes(audience)) {
    throw new AuthError(codes.INVALID_TOKEN, 'audience');
  }

  if (payload.token_use && payload.token_use !== 'access') {
    throw new AuthError(codes.INVALID_TOKEN, 'token_use');
  }

  const cnf = payload.cnf;
  if (!cnf || typeof cnf !== 'object' || typeof cnf.jkt !== 'string' || !JKT_PATTERN.test(cnf.jkt)) {
    throw new AuthError(codes.INVALID_TOKEN, 'cnf');
  }

  const granted = parseScope(payload.scope);
  for (const required of scope) {
    if (!granted.has(required)) {
      throw new AuthError(codes.INSUFFICIENT_SCOPE, `scope:${required}`);
    }
  }

  return { header, payload };
}
