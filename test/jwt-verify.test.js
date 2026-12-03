import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createJwksClient } from '../src/jwt/jwks.js';
import { verifyAccessToken } from '../src/jwt/verify.js';
import { AuthError } from '../src/util/errors.js';
import { rsaKeyPair, makeAccessToken, jwksFor, staticFetch } from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';

function clientFor(key, options = {}) {
  return createJwksClient({
    url: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(key)),
    ...options,
  });
}

test('accepts a correctly signed RS256 access token', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });

  const result = await verifyAccessToken({
    token,
    issuer: ISSUER,
    audience: AUDIENCE,
    scope: ['items.read'],
    jwks: clientFor(key),
  });

  assert.equal(result.payload.sub, 'client-1');
  assert.equal(result.header.kid, 'key-1');
});

test('accepts an audience given as an array', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { aud: ['https://other.example.com', AUDIENCE] },
  });

  const result = await verifyAccessToken({
    token,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks: clientFor(key),
  });

  assert.equal(result.payload.sub, 'client-1');
});

test('rejects a token signed by an unknown key', async () => {
  const trusted = rsaKeyPair('key-1');
  const attacker = rsaKeyPair('key-1');
  const token = makeAccessToken({ key: attacker, issuer: ISSUER, audience: AUDIENCE });

  await assert.rejects(
    verifyAccessToken({
      token,
      issuer: ISSUER,
      audience: AUDIENCE,
      jwks: clientFor(trusted),
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('rejects an expired token', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    expiresIn: -120,
  });

  await assert.rejects(
    verifyAccessToken({
      token,
      issuer: ISSUER,
      audience: AUDIENCE,
      jwks: clientFor(key),
    }),
    (error) => error instanceof AuthError && error.detail === 'expired',
  );
});

test('rejects a token issued by another issuer', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    issuer: 'https://evil.example.com',
    audience: AUDIENCE,
  });

  await assert.rejects(
    verifyAccessToken({
      token,
      issuer: ISSUER,
      audience: AUDIENCE,
      jwks: clientFor(key),
    }),
    (error) => error instanceof AuthError && error.detail === 'issuer',
  );
});

test('rejects a token addressed to another audience', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: 'https://other.example.com',
  });

  await assert.rejects(
    verifyAccessToken({
      token,
      issuer: ISSUER,
      audience: AUDIENCE,
      jwks: clientFor(key),
    }),
    (error) => error instanceof AuthError && error.detail === 'audience',
  );
});

test('rejects a token that lacks a required scope', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { scope: 'items.write' },
  });

  await assert.rejects(
    verifyAccessToken({
      token,
      issuer: ISSUER,
      audience: AUDIENCE,
      scope: ['items.read'],
      jwks: clientFor(key),
    }),
    (error) => error instanceof AuthError && error.code === 'insufficient_scope',
  );
});

test('rejects a structurally malformed token', async () => {
  const key = rsaKeyPair('key-1');

  await assert.rejects(
    verifyAccessToken({
      token: 'not-a-jwt',
      issuer: ISSUER,
      audience: AUDIENCE,
      jwks: clientFor(key),
    }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});
