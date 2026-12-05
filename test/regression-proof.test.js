import { test } from 'node:test';
import assert from 'node:assert/strict';
import { verifyProof } from '../src/dpop/verify.js';
import { createReplayStore } from '../src/dpop/replay.js';
import { jwkThumbprint } from '../src/dpop/thumbprint.js';
import { AuthError } from '../src/util/errors.js';
import { base64url, sha256 } from '../src/util/encoding.js';
import { rsaKeyPair, ecKeyPair, makeAccessToken, makeProof, athFor } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';

function tokenFor(key) {
  return makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });
}

function verify(proof, accessToken, options = {}) {
  return verifyProof({
    proof,
    method: 'GET',
    url: URL,
    accessToken,
    replay: options.replay ?? createReplayStore(),
    ...options,
  });
}

function rejectWith(proof, accessToken, detail) {
  return assert.rejects(
    verify(proof, accessToken),
    (error) => error instanceof AuthError
      && error.code === 'invalid_dpop_proof'
      && error.detail === detail,
  );
}

test('htu: a sibling path on the same host does not prefix-match', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    url: 'https://api.example.com/v1/items-evil',
  });
  await rejectWith(proof, accessToken, 'htu');
});

test('htu: the query string must match exactly and cannot be dropped', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);

  const extraQuery = makeProof({ key, accessToken, url: `${URL}?x=1` });
  await rejectWith(extraQuery, accessToken, 'htu');

  const missingQuery = makeProof({ key, accessToken, url: URL });
  await assert.rejects(
    verifyProof({
      proof: missingQuery,
      method: 'GET',
      url: `${URL}?x=1`,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.detail === 'htu',
  );
});

test('htu: normalization accepts a default port and decoded unreserved chars', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    url: 'https://api.example.com:443/v1/items',
  });

  const result = await verify(proof, accessToken);
  assert.equal(result.payload.htu, 'https://api.example.com:443/v1/items');
});

test('htm: a lowercase method does not match the served uppercase method', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, method: 'get' });
  await rejectWith(proof, accessToken, 'htm');
});

test('iat: a proof minted far in the future is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    iat: Math.floor(Date.now() / 1000) + 365 * 24 * 60 * 60,
  });
  await rejectWith(proof, accessToken, 'iat');
});

test('iat: a proof within the clock skew is still accepted', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    iat: Math.floor(Date.now() / 1000) + 30,
  });
  const result = await verify(proof, accessToken);
  assert.equal(typeof result.thumbprint, 'string');
});

test('ath: replacing the token signature invalidates the hash', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken });
  const [header, payload] = accessToken.split('.');
  const tamperedToken = `${header}.${payload}.${base64url(sha256('forged-signature'))}`;

  await assert.rejects(
    verify(proof, tamperedToken),
    (error) => error instanceof AuthError && error.detail === 'ath',
  );
});

test('ath: hashing only header.payload does not bind the signature', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const [header, payload] = accessToken.split('.');
  const weakAth = base64url(sha256(`${header}.${payload}`));
  const proof = makeProof({ key, accessToken, claims: { ath: weakAth } });

  await rejectWith(proof, accessToken, 'ath');
});

test('alg: an ES256 proof header over an RSA key is rejected', async () => {
  const rsa = rsaKeyPair();
  const accessToken = tokenFor(rsa);
  const proof = makeProof({ key: rsa, accessToken, alg: 'ES256' });
  await rejectWith(proof, accessToken, 'alg_key_mismatch');
});

test('alg: an HMAC proof algorithm is rejected', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, alg: 'HS256' });
  await assert.rejects(
    verify(proof, accessToken),
    (error) => error instanceof AuthError && error.code === 'invalid_dpop_proof',
  );
});

test('replay (INC-2419): concurrent retries with the same (key, jti) admit exactly one', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, jti: 'shared-jti' });
  const replay = createReplayStore();

  const outcomes = await Promise.allSettled([
    verify(proof, accessToken, { replay }),
    verify(proof, accessToken, { replay }),
  ]);

  const fulfilled = outcomes.filter((outcome) => outcome.status === 'fulfilled');
  const rejected = outcomes.filter((outcome) => outcome.status === 'rejected');
  assert.equal(fulfilled.length, 1);
  assert.equal(rejected.length, 1);
  assert.equal(rejected[0].reason.code, 'invalid_dpop_proof');
});

test('replay: the same jti under two different proof keys is not a collision', async () => {
  const first = rsaKeyPair();
  const second = rsaKeyPair();
  const replay = createReplayStore();

  const firstProof = makeProof({
    key: first,
    accessToken: tokenFor(first),
    jti: 'same-jti',
  });
  const secondProof = makeProof({
    key: second,
    accessToken: tokenFor(second),
    jti: 'same-jti',
  });

  await verify(firstProof, tokenFor(first), { replay });
  const result = await verify(secondProof, tokenFor(second), { replay });
  assert.equal(result.payload.jti, 'same-jti');
});

test('thumbprint: descriptive members (kid, use, alg) do not change the digest', () => {
  const key = rsaKeyPair();
  const baseline = jwkThumbprint(key.publicJwk);
  const decorated = { ...key.publicJwk, kid: 'rotated-1', use: 'sig', alg: 'RS256' };

  assert.equal(jwkThumbprint(decorated), baseline);
  assert.match(baseline, /^[A-Za-z0-9_-]{43}$/);
});

test('thumbprint: an EC key with extra members still matches its canonical digest', () => {
  const key = ecKeyPair();
  const baseline = jwkThumbprint(key.publicJwk);
  const decorated = { ...key.publicJwk, kid: 'ec-1', key_ops: ['sign'] };

  assert.equal(jwkThumbprint(decorated), baseline);
});

test('ath helper sanity: the full-token digest matches a freshly computed one', () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  assert.equal(athFor(accessToken), base64url(sha256(Buffer.from(accessToken, 'ascii'))));
});
