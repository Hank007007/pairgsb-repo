import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHandler } from '../src/server/handler.js';
import { AuthError } from '../src/util/errors.js';
import {
  rsaKeyPair,
  makeAccessToken,
  makeProof,
  jwksFor,
  staticFetch,
  jwkThumbprint,
} from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';

function setup() {
  const key = rsaKeyPair('key-1');
  let routeCalls = 0;
  const handler = createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(key)),
  });
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const requestFor = (proof) => ({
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
  return { key, handler, accessToken, requestFor, calls: () => routeCalls };
}

test('pipeline (INC-2419): two concurrent retries reach the downstream route once', async () => {
  const { key, handler, accessToken, requestFor, calls } = setup();
  const proof = makeProof({ key, accessToken, jti: 'retry-jti', url: URL });

  const outcomes = await Promise.allSettled([
    handler.handle(requestFor(proof)),
    handler.handle(requestFor(proof)),
  ]);

  const fulfilled = outcomes.filter((outcome) => outcome.status === 'fulfilled');
  const rejected = outcomes.filter((outcome) => outcome.status === 'rejected');
  assert.equal(fulfilled.length, 1);
  assert.equal(rejected.length, 1);
  assert.equal(rejected[0].reason.code, 'invalid_dpop_proof');
  assert.equal(calls(), 1);
});

test('pipeline: a valid happy-path request still reaches the route with its jkt', async () => {
  const { key, handler, accessToken, requestFor } = setup();
  const proof = makeProof({ key, accessToken, url: URL });

  const result = await handler.handle(requestFor(proof));
  assert.equal(result.status, 200);
});

test('pipeline: an oversized DPoP header is rejected before parsing', async () => {
  const { key, handler, accessToken } = setup();
  const oversized = `a.${'b'.repeat(9000)}.c`;

  await assert.rejects(
    handler.handle({
      method: 'GET',
      url: URL,
      headers: {
        authorization: `DPoP ${accessToken}`,
        dpop: oversized,
      },
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});
