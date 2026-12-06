import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHandler } from '../src/server/handler.js';
import { verifyProof } from '../src/dpop/verify.js';
import { createReplayStore, ReplayStore } from '../src/dpop/replay.js';
import { AuthError } from '../src/util/errors.js';
import { rsaKeyPair, makeAccessToken, makeProof, jwksFor, staticFetch, jwkThumbprint } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';

function tokenFor(key) {
  return makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });
}

test('replay scope: the same jti under two different proof keys is not a collision', async () => {
  const firstKey = rsaKeyPair();
  const secondKey = rsaKeyPair();
  const replay = createReplayStore();

  const firstToken = tokenFor(firstKey);
  const secondToken = tokenFor(secondKey);
  const firstProof = makeProof({ key: firstKey, accessToken: firstToken, jti: 'shared-jti' });
  const secondProof = makeProof({ key: secondKey, accessToken: secondToken, jti: 'shared-jti' });

  const first = await verifyProof({
    proof: firstProof, method: 'GET', url: URL, accessToken: firstToken, replay,
  });
  const second = await verifyProof({
    proof: secondProof, method: 'GET', url: URL, accessToken: secondToken, replay,
  });

  assert.equal(first.payload.jti, 'shared-jti');
  assert.equal(second.payload.jti, 'shared-jti');
  assert.notEqual(first.thumbprint, second.thumbprint);
});

test('replay atomicity: concurrent verifications of the same (key, jti) admit exactly one', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const proof = makeProof({ key, accessToken, jti: 'concurrent-jti' });
  const replay = createReplayStore();

  const outcomes = await Promise.allSettled([
    verifyProof({ proof, method: 'GET', url: URL, accessToken, replay }),
    verifyProof({ proof, method: 'GET', url: URL, accessToken, replay }),
    verifyProof({ proof, method: 'GET', url: URL, accessToken, replay }),
  ]);

  const fulfilled = outcomes.filter((outcome) => outcome.status === 'fulfilled');
  const rejected = outcomes.filter((outcome) => outcome.status === 'rejected');
  assert.equal(fulfilled.length, 1);
  assert.equal(rejected.length, 2);
  for (const outcome of rejected) {
    assert.equal(outcome.reason.code, 'invalid_dpop_proof');
    assert.equal(outcome.reason.detail, 'replay');
  }
});

test('INC-2419: concurrent retries through the handler invoke the downstream route once', async () => {
  const key = rsaKeyPair('key-1');
  const replay = createReplayStore();
  let routeCalls = 0;
  const handler = createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(key)),
    replay,
  });
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const proof = makeProof({ key, accessToken, jti: 'inc-2419-retry' });
  const request = () => ({
    method: 'GET',
    url: URL,
    headers: {
      authorization: `DPoP ${accessToken}`,
      dpop: proof,
    },
    route: () => {
      routeCalls += 1;
      return { status: 200 };
    },
  });

  const outcomes = await Promise.allSettled([
    handler.handle(request()),
    handler.handle(request()),
  ]);

  const fulfilled = outcomes.filter((outcome) => outcome.status === 'fulfilled');
  const rejected = outcomes.filter((outcome) => outcome.status === 'rejected');
  assert.equal(fulfilled.length, 1);
  assert.equal(rejected.length, 1);
  assert.equal(fulfilled[0].value.status, 200);
  assert.equal(rejected[0].reason instanceof AuthError, true);
  assert.equal(rejected[0].reason.code, 'invalid_dpop_proof');
  assert.equal(rejected[0].reason.detail, 'replay');
  assert.equal(routeCalls, 1);
});

test('replay: distinct jtis for the same key under concurrency are both consumed', async () => {
  const key = rsaKeyPair();
  const accessToken = tokenFor(key);
  const replay = createReplayStore();
  const firstProof = makeProof({ key, accessToken, jti: 'jti-a' });
  const secondProof = makeProof({ key, accessToken, jti: 'jti-b' });

  const outcomes = await Promise.allSettled([
    verifyProof({ proof: firstProof, method: 'GET', url: URL, accessToken, replay }),
    verifyProof({ proof: secondProof, method: 'GET', url: URL, accessToken, replay }),
  ]);

  assert.equal(outcomes.every((outcome) => outcome.status === 'fulfilled'), true);
  assert.equal(replay.size, 2);
});

test('replay store: the composite scope isolates keys and honours the supplied retention window', async () => {
  const store = new ReplayStore({ windowSec: 300 });
  const now = Math.floor(Date.now() / 1000);

  assert.equal(await store.consume('thumb-A', 'jti-1', now, 300), true);
  assert.equal(await store.consume('thumb-B', 'jti-1', now, 300), true);
  assert.equal(await store.consume('thumb-A', 'jti-1', now, 300), false);
  assert.equal(store.size, 2);

  // An entry whose proof window has elapsed is purged and the identifier
  // can be recorded again (the proof itself would already be stale).
  const shortLived = new ReplayStore({ windowSec: 1 });
  assert.equal(await shortLived.consume('thumb-C', 'old-jti', now - 10, 1), true);
  assert.equal(await shortLived.consume('thumb-C', 'old-jti', now, 1), true);
  assert.equal(shortLived.size, 1);
});

test('replay store: the legacy consume(jti, iat) form remains supported', async () => {
  const store = createReplayStore();
  const now = Math.floor(Date.now() / 1000);
  assert.equal(await store.consume('legacy-jti', now), true);
  assert.equal(await store.consume('legacy-jti', now), false);
});
