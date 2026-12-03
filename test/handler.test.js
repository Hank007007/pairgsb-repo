import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHandler, parseAuthorization } from '../src/server/handler.js';
import { AuthError } from '../src/util/errors.js';
import { rsaKeyPair, makeAccessToken, makeProof, jwksFor, jwkThumbprint, staticFetch } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const URL = 'https://api.example.com/v1/items';

function build(keys, overrides = {}) {
  return createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(...[].concat(keys))),
    ...overrides,
  });
}

function requestFor(accessToken, proof, extra = {}) {
  return {
    method: 'GET',
    url: URL,
    headers: {
      authorization: `DPoP ${accessToken}`,
      dpop: proof,
    },
    ...extra,
  };
}

test('admits a request whose token and proof belong to the same key', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });
  const handler = build(key);

  const result = await handler.handle(
    requestFor(accessToken, proof, {
      route: ({ payload, jkt }) => ({ status: 200, sub: payload.sub, jkt }),
    }),
  );

  assert.equal(result.status, 200);
  assert.equal(result.sub, 'client-1');
});

test('reads the token from a DPoP authorization header', () => {
  assert.equal(parseAuthorization('DPoP abc.def.ghi'), 'abc.def.ghi');
  assert.throws(
    () => parseAuthorization('Bearer abc.def.ghi'),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});

test('rejects a request without an authorization header', async () => {
  const key = rsaKeyPair('key-1');
  const handler = build(key);

  await assert.rejects(
    handler.handle({ method: 'GET', url: URL, headers: { dpop: 'x.y.z' } }),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});

test('rejects a request without a DPoP header', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const handler = build(key);

  await assert.rejects(
    handler.handle({ method: 'GET', url: URL, headers: { authorization: `DPoP ${accessToken}` } }),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});

test('rejects a request whose scope is insufficient', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { scope: 'items.write', cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });
  const handler = build(key);

  await assert.rejects(
    handler.handle(requestFor(accessToken, proof, { scope: ['items.read'] })),
    (error) => error instanceof AuthError && error.code === 'insufficient_scope',
  );
});

test('passes the token claims and thumbprint to the route', async () => {
  const key = rsaKeyPair('key-1');
  const expectedJkt = jwkThumbprint(key.publicJwk);
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: expectedJkt } },
  });
  const proof = makeProof({ key, accessToken, method: 'GET', url: URL });
  const handler = build(key);

  const result = await handler.handle(
    requestFor(accessToken, proof, {
      route: ({ jkt }) => ({ jkt }),
    }),
  );

  assert.equal(result.jkt, expectedJkt);
});
