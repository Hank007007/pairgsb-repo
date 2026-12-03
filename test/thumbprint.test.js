import { test } from 'node:test';
import assert from 'node:assert/strict';
import { jwkThumbprint, keyThumbprint } from '../src/dpop/thumbprint.js';
import { ecKeyPair, rsaKeyPair } from './helpers.js';

test('produces a 43-character base64url digest for an RSA key', () => {
  const key = rsaKeyPair();

  const thumbprint = jwkThumbprint(key.publicJwk);

  assert.match(thumbprint, /^[A-Za-z0-9_-]{43}$/);
});

test('is stable for repeated calls with the same key', () => {
  const key = rsaKeyPair();

  assert.equal(jwkThumbprint(key.publicJwk), jwkThumbprint(key.publicJwk));
});

test('differs between distinct keys', () => {
  const first = rsaKeyPair();
  const second = rsaKeyPair();

  assert.notEqual(jwkThumbprint(first.publicJwk), jwkThumbprint(second.publicJwk));
});

test('can be computed from a public KeyObject', () => {
  const key = rsaKeyPair();

  assert.equal(keyThumbprint(key.publicKey), jwkThumbprint(key.publicJwk));
});

test('works for EC keys as well', () => {
  const key = ecKeyPair();

  assert.match(jwkThumbprint(key.publicJwk), /^[A-Za-z0-9_-]{43}$/);
});
