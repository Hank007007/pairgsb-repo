import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHandler } from '../src/server/handler.js';
import { AuthError } from '../src/util/errors.js';
import {
  rsaKeyPair,
  ecKeyPair,
  makeAccessToken,
  makeProof,
  jwksFor,
  staticFetch,
  jwkThumbprint,
} from './helpers.js';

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

function expectInvalidToken(promise, detail) {
  return assert.rejects(
    promise,
    (error) => error instanceof AuthError
      && error.code === 'invalid_token'
      && (detail === undefined || error.detail === detail),
  );
}

test('binding: a self-minted proof whose JWK carries the victim jkt is rejected', async () => {
  const victim = rsaKeyPair('victim-key');
  const attacker = rsaKeyPair('attacker-key');
  const victimJkt = jwkThumbprint(victim.publicJwk);

  const accessToken = makeAccessToken({
    key: victim,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: victimJkt } },
  });
  // The attacker signs with its own key but plants the token's fingerprint
  // inside the proof header JWK, exactly as the security review reproduced.
  const spoofedJwk = { ...attacker.publicJwk, jkt: victimJkt };
  const proof = makeProof({
    key: attacker,
    accessToken,
    url: URL,
    header: { jwk: spoofedJwk },
  });
  const handler = build(victim);

  await expectInvalidToken(handler.handle(requestFor(accessToken, proof)), 'cnf');
});

test('binding: a token without cnf.jkt has no bearer fallback', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });
  const proof = makeProof({ key, accessToken, url: URL });
  const handler = build(key);

  await expectInvalidToken(handler.handle(requestFor(accessToken, proof)), 'cnf');
});

test('binding: a malformed cnf.jkt (wrong length or alphabet) rejects the token', async () => {
  const key = rsaKeyPair('key-1');
  const handler = build(key);

  for (const badJkt of ['too-short', 'A'.repeat(44), `${'A'.repeat(42)}!`]) {
    const accessToken = makeAccessToken({
      key,
      issuer: ISSUER,
      audience: AUDIENCE,
      claims: { cnf: { jkt: badJkt } },
    });
    const proof = makeProof({ key, accessToken, url: URL });
    await expectInvalidToken(handler.handle(requestFor(accessToken, proof)), 'cnf');
  }
});

test('binding: a token bound to another key rejects a proof signed by a different key (INC-2317)', async () => {
  const tokenKey = rsaKeyPair('token-key');
  const proofKey = rsaKeyPair('proof-key');
  const accessToken = makeAccessToken({
    key: tokenKey,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(tokenKey.publicJwk) } },
  });
  const proof = makeProof({ key: proofKey, accessToken, url: URL });
  const handler = build(tokenKey);

  await expectInvalidToken(handler.handle(requestFor(accessToken, proof)), 'cnf');
});

test('binding: extra JWK members (kid/use/alg/key_ops) do not change the canonical thumbprint', async () => {
  const key = rsaKeyPair('rotated-proof-key');
  const canonicalJkt = jwkThumbprint(key.publicJwk);
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: canonicalJkt } },
  });
  const decoratedJwk = { ...key.publicJwk, use: 'sig', alg: 'RS256', key_ops: ['sign'] };
  const proof = makeProof({
    key,
    accessToken,
    url: URL,
    header: { jwk: decoratedJwk },
  });
  const handler = build(key);

  const result = await handler.handle(
    requestFor(accessToken, proof, { route: ({ jkt }) => ({ status: 200, jkt }) }),
  );

  assert.equal(result.status, 200);
  assert.equal(result.jkt, canonicalJkt);
  assert.match(result.jkt, /^[A-Za-z0-9_-]{43}$/);
});

test('binding: an EC P-256 DPoP flow binds the canonical EC thumbprint', async () => {
  const key = ecKeyPair('ec-proof-key');
  const expectedJkt = jwkThumbprint(key.publicJwk);
  const accessToken = makeAccessToken({
    key,
    alg: 'ES256',
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: expectedJkt } },
  });
  const proof = makeProof({ key, alg: 'ES256', accessToken, url: URL });
  const handler = build(key);

  const result = await handler.handle(
    requestFor(accessToken, proof, { route: ({ jkt }) => ({ status: 200, jkt }) }),
  );

  assert.equal(result.status, 200);
  assert.equal(result.jkt, expectedJkt);
});

test('transport: more than one DPoP header is an invalid_request before parsing', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const proof = makeProof({ key, accessToken, url: URL });
  const handler = build(key);

  await assert.rejects(
    handler.handle({
      method: 'GET',
      url: URL,
      headers: {
        authorization: `DPoP ${accessToken}`,
        dpop: [proof, proof],
      },
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});

test('transport: an oversized DPoP header is rejected as invalid_request', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const handler = build(key);

  await assert.rejects(
    handler.handle({
      method: 'GET',
      url: URL,
      headers: {
        authorization: `DPoP ${accessToken}`,
        dpop: `a.${'b'.repeat(9000)}.c`,
      },
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_request',
  );
});
