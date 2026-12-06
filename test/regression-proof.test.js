import { test } from 'node:test';
import assert from 'node:assert/strict';
import { verifyProof } from '../src/dpop/verify.js';
import { createReplayStore } from '../src/dpop/replay.js';
import { jwkThumbprint } from '../src/dpop/thumbprint.js';
import { AuthError } from '../src/util/errors.js';
import { base64url, sha256 } from '../src/util/encoding.js';
import { rsaKeyPair, ecKeyPair, makeAccessToken, makeProof } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';
const NOW = Math.floor(Date.now() / 1000);

function tokenFor(key, options = {}) {
  return makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE, ...options });
}

function verify(proof, accessToken, options = {}) {
  return verifyProof({
    proof,
    method: 'GET',
    url: URL,
    accessToken,
    replay: createReplayStore(),
    ...options,
  });
}

function expectProofError(promise, detail) {
  return assert.rejects(
    promise,
    (error) => error instanceof AuthError
      && error.code === 'invalid_dpop_proof'
      && (detail === undefined || error.detail === detail),
  );
}

test('htu: a sibling path on the same host never prefix-matches', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, url: 'https://api.example.com/v1/items-evil' });
  await expectProofError(verify(proof, accessToken), 'htu');
});

test('htu: a trailing slash is significant', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, url: `${URL}/` });
  await expectProofError(verify(proof, accessToken), 'htu');
});

test('htu: the query string is part of the exact comparison and cannot be dropped', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);

  const withQuery = makeProof({ key, accessToken, url: `${URL}?x=1` });
  await expectProofError(verify(withQuery, accessToken), 'htu');

  const withoutQuery = makeProof({ key, accessToken, url: URL });
  await expectProofError(
    verifyProof({
      proof: withoutQuery,
      method: 'GET',
      url: `${URL}?x=1`,
      accessToken,
      replay: createReplayStore(),
    }),
    'htu',
  );

  const reordered = makeProof({ key, accessToken, url: `${URL}?a=1&b=2` });
  await expectProofError(
    verifyProof({
      proof: reordered,
      method: 'GET',
      url: `${URL}?b=2&a=1`,
      accessToken,
      replay: createReplayStore(),
    }),
    'htu',
  );
});

test('htu: an empty query ("?") is treated as no query', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, url: `${URL}?` });
  const result = await verify(proof, accessToken);
  assert.equal(result.payload.htm, 'GET');
});

test('htu: normalization accepts default ports, case-insensitive scheme/host, dot segments and unreserved escapes', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const variants = [
    'https://api.example.com:443/v1/items',
    'HTTPS://API.Example.COM/v1/items',
    'https://api.example.com/v1/a/../items',
    'https://api.example.com/v1/./items',
    'https://api.example.com/v1/%69tems',
    'https://api.example.com/v1/%2e/items',
  ];
  for (const htu of variants) {
    const proof = makeProof({ key, accessToken, url: htu });
    const result = await verify(proof, accessToken);
    assert.equal(result.payload.htu, htu);
  }
});

test('htu: a non-default port is kept and compared numerically', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, url: 'https://api.example.com:8443/v1/items' });
  await expectProofError(verify(proof, accessToken), 'htu');
});

test('htm: a lowercase method does not match the served uppercase method', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, method: 'get' });
  await expectProofError(verify(proof, accessToken), 'htm');
});

test('htm: a mismatched method is rejected and an exact match is accepted', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const postProof = makeProof({ key, accessToken, method: 'POST' });
  await expectProofError(verify(postProof, accessToken), 'htm');

  const exactPost = makeProof({ key, accessToken, method: 'POST' });
  const result = await verifyProof({
    proof: exactPost,
    method: 'POST',
    url: URL,
    accessToken,
    replay: createReplayStore(),
  });
  assert.equal(result.payload.htm, 'POST');
});

test('iat: a proof one year in the future is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, iat: NOW + 365 * 24 * 60 * 60 });
  await expectProofError(verify(proof, accessToken), 'iat');
});

test('iat: a proof inside the clock skew window is accepted', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, iat: NOW + 30 });
  const result = await verify(proof, accessToken);
  assert.match(result.thumbprint, /^[A-Za-z0-9_-]{43}$/);
});

test('iat: a missing or non-numeric iat is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const missingIat = makeProof({ key, accessToken, claims: { iat: undefined } });
  await expectProofError(verify(missingIat, accessToken), 'iat');

  const stringIat = makeProof({ key, accessToken, claims: { iat: 'not-a-number' } });
  await expectProofError(verify(stringIat, accessToken), 'iat');
});

test('ath: swapping the token signature with a legacy two-segment ath is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const [header, payload] = accessToken.split('.');
  // The vulnerable construction hashed only `header.payload`; swapping the
  // third signature segment leaves that digest unchanged.
  const legacyAth = base64url(sha256(`${header}.${payload}`));
  const proof = makeProof({ key, accessToken, claims: { ath: legacyAth } });
  const tamperedToken = `${header}.${payload}.${base64url(sha256('replaced-signature'))}`;

  await expectProofError(verify(proof, tamperedToken), 'ath');
});

test('ath: a digest over only header.payload is not accepted', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const [header, payload] = accessToken.split('.');
  const weakAth = base64url(sha256(`${header}.${payload}`));
  const proof = makeProof({ key, accessToken, claims: { ath: weakAth } });
  await expectProofError(verify(proof, accessToken), 'ath');
});

test('ath: a malformed ath value is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, claims: { ath: 'not base64url!' } });
  await expectProofError(verify(proof, accessToken), 'ath');
});

test('alg: ES256 declared over an RSA key is rejected as an algorithm/key mismatch', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, alg: 'ES256' });
  await expectProofError(verify(proof, accessToken), 'alg_key_mismatch');
});

test('alg: an HMAC proof algorithm is rejected from the allowlist', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, alg: 'HS256' });
  await expectProofError(verify(proof, accessToken), 'alg');
});

test('jwk: a symmetric (kty oct) proof key is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const symmetricJwk = { kty: 'oct', k: base64url(Buffer.from('a-secret-key-bytes')) };
  const proof = makeProof({ key, accessToken, header: { jwk: symmetricJwk } });
  await expectProofError(verify(proof, accessToken), 'symmetric_jwk');
});

test('jwk: a key carrying private material is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, header: { jwk: key.privateJwk } });
  await expectProofError(verify(proof, accessToken), 'private_key');
});

test('signature: an ES256 proof with a genuine EC key verifies end to end', async () => {
  const key = ecKeyPair('ec-proof');
  const accessToken = tokenFor(rsaKeyPair());
  const proof = makeProof({ key, alg: 'ES256', accessToken, url: URL });

  const result = await verify(proof, accessToken);
  assert.equal(result.header.alg, 'ES256');
  assert.match(result.thumbprint, /^[A-Za-z0-9_-]{43}$/);
});

test('thumbprint: matches the RFC 7638 vector even with kid/alg members present', () => {
  const rfcKey = {
    kty: 'RSA',
    n: '0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXArwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lFd2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw',
    e: 'AQAB',
    alg: 'RS256',
    kid: '2011-04-29',
  };

  assert.equal(jwkThumbprint(rfcKey), 'NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs');
});

test('thumbprint: descriptive members never change the digest for RSA or EC keys', () => {
  const rsa = rsaKeyPair('rsa-kid');
  assert.equal(
    jwkThumbprint({ ...rsa.publicJwk, use: 'sig', alg: 'RS256', key_ops: ['sign'] }),
    jwkThumbprint(rsa.publicJwk),
  );

  const ec = ecKeyPair('ec-kid');
  assert.equal(
    jwkThumbprint({ ...ec.publicJwk, use: 'sig', alg: 'ES256', key_ops: ['sign'] }),
    jwkThumbprint(ec.publicJwk),
  );
});
