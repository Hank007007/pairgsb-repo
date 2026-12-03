import { createHash, generateKeyPairSync, sign as cryptoSign } from 'node:crypto';
import { base64url } from '../src/util/encoding.js';
import { jwkThumbprint } from '../src/dpop/thumbprint.js';

function describe(privateKey, publicKey, kid) {
  const publicJwk = publicKey.export({ format: 'jwk' });
  const privateJwk = privateKey.export({ format: 'jwk' });
  if (kid !== undefined) {
    publicJwk.kid = kid;
    privateJwk.kid = kid;
  }
  return { privateKey, publicKey, publicJwk, privateJwk, kid };
}

/**
 * Generate an RSA key pair usable for RS256.
 *
 * @param {string} [kid]
 */
export function rsaKeyPair(kid) {
  const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
  return describe(privateKey, publicKey, kid);
}

/**
 * Generate an EC P-256 key pair usable for ES256.
 *
 * @param {string} [kid]
 */
export function ecKeyPair(kid) {
  const { privateKey, publicKey } = generateKeyPairSync('ec', { namedCurve: 'P-256' });
  return describe(privateKey, publicKey, kid);
}

/**
 * Sign a JWS compact serialization.
 *
 * @param {object} header
 * @param {object} payload
 * @param {import('node:crypto').KeyObject} key private key
 * @param {string} [alg]
 * @returns {string}
 */
export function signJwt(header, payload, key, alg = header.alg) {
  const encodedHeader = base64url(JSON.stringify(header));
  const encodedPayload = base64url(JSON.stringify(payload));
  const signingInput = `${encodedHeader}.${encodedPayload}`;
  const digest = alg.endsWith('256') ? 'sha256' : alg.endsWith('384') ? 'sha384' : 'sha512';
  const options = alg.startsWith('ES')
    ? { key, dsaEncoding: 'ieee-p1363' }
    : alg.startsWith('PS')
      ? { key, padding: 6, saltLength: Number(alg.slice(2)) / 8 }
      : { key };
  const signature = cryptoSign(digest, Buffer.from(signingInput, 'utf8'), options);
  return `${signingInput}.${base64url(signature)}`;
}

/**
 * Build an access token.
 *
 * @param {object} options
 * @param {object} options.key key pair from rsaKeyPair/ecKeyPair
 * @param {object} [options.claims]
 * @param {object} [options.header]
 * @param {string} [options.alg]
 * @param {string} [options.issuer]
 * @param {string} [options.audience]
 * @param {number} [options.expiresIn]
 */
export function makeAccessToken({
  key,
  claims = {},
  header = {},
  alg = 'RS256',
  issuer = 'https://issuer.example.com',
  audience = 'https://api.example.com',
  expiresIn = 300,
} = {}) {
  const now = Math.floor(Date.now() / 1000);
  const payload = {
    iss: issuer,
    aud: audience,
    iat: now,
    exp: now + expiresIn,
    sub: 'client-1',
    scope: 'items.read',
    ...claims,
  };
  const fullHeader = {
    alg,
    typ: 'at+jwt',
    ...(key.kid ? { kid: key.kid } : {}),
    ...header,
  };
  return signJwt(fullHeader, payload, key.privateKey, alg);
}

function stripPrivate(jwk) {
  const copy = { ...jwk };
  for (const member of ['d', 'p', 'q', 'dp', 'dq', 'qi', 'k']) {
    delete copy[member];
  }
  return copy;
}

/**
 * Compute the `ath` value carried by a proof for the given token.
 *
 * @param {string} accessToken
 * @returns {string}
 */
export function athFor(accessToken) {
  const [header, payload] = accessToken.split('.');
  return base64url(createHash('sha256').update(`${header}.${payload}`, 'utf8').digest());
}

/**
 * Build a DPoP proof for a token.
 *
 * @param {object} options
 * @param {object} options.key proof key
 * @param {string} options.accessToken
 * @param {string} [options.method]
 * @param {string} [options.url]
 * @param {string} [options.jti]
 * @param {number} [options.iat]
 * @param {object} [options.claims] overrides applied last
 * @param {object} [options.header] overrides applied last
 * @param {string} [options.alg]
 * @param {boolean} [options.includeAth]
 */
export function makeProof({
  key,
  accessToken,
  method = 'GET',
  url = 'https://api.example.com/v1/items',
  jti = `jti-${Math.random().toString(36).slice(2)}`,
  iat = Math.floor(Date.now() / 1000),
  claims = {},
  header = {},
  alg = 'RS256',
  includeAth = true,
}) {
  const payload = {
    htm: method,
    htu: url,
    iat,
    jti,
    ...(includeAth ? { ath: athFor(accessToken) } : {}),
    ...claims,
  };
  const fullHeader = {
    typ: 'dpop+jwt',
    alg,
    jwk: stripPrivate(key.publicJwk),
    ...header,
  };
  return signJwt(fullHeader, payload, key.privateKey, alg);
}

/**
 * A JWKS document for the given keys.
 *
 * @param {...object} keys
 */
export function jwksFor(...keys) {
  return {
    keys: keys.map((entry) => ({
      ...stripPrivate(entry.publicJwk),
      use: 'sig',
      alg: entry.alg ?? (entry.publicJwk.kty === 'EC' ? 'ES256' : 'RS256'),
    })),
  };
}

/**
 * A JWKS fetch function that always serves the given document.
 *
 * @param {object} document
 */
export function staticFetch(document) {
  return async () => document;
}

/**
 * A mutable JWKS source whose contents can be changed between calls.
 *
 * @param {object} initial
 */
export function mutableFetch(initial) {
  let current = initial;
  let count = 0;
  return {
    async fetch() {
      count += 1;
      return current;
    },
    set(document) {
      current = document;
    },
    calls() {
      return count;
    },
  };
}

export { jwkThumbprint };
