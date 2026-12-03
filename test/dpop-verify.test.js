import { test } from 'node:test';
import assert from 'node:assert/strict';
import { verifyProof } from '../src/dpop/verify.js';
import { createReplayStore } from '../src/dpop/replay.js';
import { AuthError } from '../src/util/errors.js';
import { rsaKeyPair, makeAccessToken, makeProof } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';

function tokenFor(key) {
  return makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });
}

test('accepts a proof that matches the request and the token', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });

  const result = await verifyProof({
    proof,
    method: 'GET',
    url: URL,
    accessToken,
    replay: createReplayStore(),
  });

  assert.equal(result.payload.htm, 'GET');
  assert.equal(typeof result.thumbprint, 'string');
});

test('rejects a proof whose signature does not verify', async () => {
  const key = rsaKeyPair();
  const other = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });
  const [header, payload] = proof.split('.');
  const forged = `${header}.${payload}.${'A'.repeat(342)}`;

  await assert.rejects(
    verifyProof({
      proof: forged,
      method: 'GET',
      url: URL,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_dpop_proof',
  );
  void other;
});

test('rejects a proof with the wrong typ', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    method: 'GET',
    url: URL,
    header: { typ: 'JWT' },
  });

  await assert.rejects(
    verifyProof({
      proof,
      method: 'GET',
      url: URL,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.detail === 'typ',
  );
});

test('rejects a proof whose htu names another path', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    method: 'GET',
    url: 'https://api.example.com/v1/other',
  });

  await assert.rejects(
    verifyProof({
      proof,
      method: 'GET',
      url: URL,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.detail === 'htu',
  );
});

test('rejects a stale proof', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    method: 'GET',
    url: URL,
    iat: Math.floor(Date.now() / 1000) - 3600,
  });

  await assert.rejects(
    verifyProof({
      proof,
      method: 'GET',
      url: URL,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.detail === 'iat',
  );
});

test('rejects a proof without ath', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({
    key,
    accessToken,
    method: 'GET',
    url: URL,
    includeAth: false,
  });

  await assert.rejects(
    verifyProof({
      proof,
      method: 'GET',
      url: URL,
      accessToken,
      replay: createReplayStore(),
    }),
    (error) => error instanceof AuthError && error.detail === 'ath',
  );
});

test('rejects a replayed proof', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });
  const replay = createReplayStore();

  await verifyProof({ proof, method: 'GET', url: URL, accessToken, replay });

  await assert.rejects(
    verifyProof({ proof, method: 'GET', url: URL, accessToken, replay }),
    (error) => error instanceof AuthError && error.detail === 'replay',
  );
});
