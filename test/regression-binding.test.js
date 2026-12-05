import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { createHandler } from '../src/server/handler.js';
import { AuthError } from '../src/util/errors.js';
import { base64url } from '../src/util/encoding.js';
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

function build(keys, overrides = {}) {
  return createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(...[].concat(keys))),
    ...overrides,
  });
}

function requestFor(accessToken, proof) {
  return {
    method: 'GET',
    url: URL,
    headers: {
      authorization: `DPoP ${accessToken}`,
      dpop: proof,
    },
  };
}

function hmacToken(header, payload, secret) {
  const signingInput = `${base64url(JSON.stringify(header))}.${base64url(JSON.stringify(payload))}`;
  const signature = createHmac('sha256', secret).update(signingInput, 'utf8').digest();
  return `${signingInput}.${base64url(signature)}`;
}

test('binding: a proof key whose injected jkt matches the token is still rejected', async () => {
  const victim = rsaKeyPair('key-1');
  const attacker = rsaKeyPair();
  attacker.publicJwk.jkt = jwkThumbprint(victim.publicJwk);
  const accessToken = makeAccessToken({
    key: victim,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(victim.publicJwk) } },
  });
  const proof = makeProof({ key: attacker, accessToken, url: URL });
  const handler = build(victim);

  await assert.rejects(
    handler.handle(requestFor(accessToken, proof)),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('binding: an access token without cnf.jkt has no bearer fallback', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: undefined },
  });
  const proof = makeProof({ key, accessToken, url: URL });
  const handler = build(key);

  await assert.rejects(
    handler.handle(requestFor(accessToken, proof)),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('binding: a malformed cnf.jkt (wrong length) rejects the token', async () => {
  const key = rsaKeyPair('key-1');
  const accessToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: 'too-short' } },
  });
  const proof = makeProof({ key, accessToken, url: URL });
  const handler = build(key);

  await assert.rejects(
    handler.handle(requestFor(accessToken, proof)),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('binding: an HS256 token keyed with a public JWKS key is rejected', async () => {
  const signing = rsaKeyPair('key-1');
  const jwks = jwksFor(signing);
  const handler = createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwks),
  });

  const now = Math.floor(Date.now() / 1000);
  const payload = {
    iss: ISSUER,
    aud: AUDIENCE,
    iat: now,
    exp: now + 300,
    sub: 'attacker',
    scope: 'items.read',
    cnf: { jkt: jwkThumbprint(signing.publicJwk) },
  };
  const header = { alg: 'HS256', typ: 'at+jwt', kid: 'key-1' };
  const secret = Buffer.from(JSON.stringify(jwks.keys[0]), 'utf8');
  const forged = hmacToken(header, payload, secret);
  const proof = makeProof({ key: signing, accessToken: forged, url: URL });

  await assert.rejects(
    handler.handle(requestFor(forged, proof)),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});
