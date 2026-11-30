'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');

const {
  verifyToken,
  checkAudience,
  checkScopes,
} = require('../lib/token/verify');
const { makeKeyPair, signToken, claimsFor, b64url } = require('../test/helpers');

const KEYS_DIR = path.join(__dirname, '..', 'testdata', 'keys');
const RSA_PEM = fs.readFileSync(path.join(KEYS_DIR, 'rsa-test.pub.pem'), 'utf8');

function rsaKeySet(keyPair) {
  return { 'rsa-1': keyPair.publicPem };
}

function compact(obj) {
  return b64url(JSON.stringify(obj));
}

function unsignedToken(claims, header = { alg: 'none', kid: 'rsa-1' }) {
  return `${compact(header)}.${compact(claims)}.`;
}

function hmacToken(claims, secret, alg = 'HS256') {
  const header = { alg, typ: 'JWT', kid: 'rsa-1' };
  const signingInput = `${compact(header)}.${compact(claims)}`;
  const digest = { HS256: 'sha256', HS384: 'sha384', HS512: 'sha512' }[alg];
  const signature = crypto
    .createHmac(digest, secret)
    .update(signingInput)
    .digest();
  return `${signingInput}.${signature.toString('base64url')}`;
}

test('a valid RS256 token verifies', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice'), keyPair);
  assert.equal(verifyToken(token, rsaKeySet(keyPair)).sub, 'alice');
});

test('an alg:none token is always rejected', () => {
  const token = unsignedToken(claimsFor('mallory'));
  assert.throws(() => verifyToken(token, { 'rsa-1': RSA_PEM }), /algorithm/);
});

test('an HS256 token signed with the RSA public PEM is rejected', () => {
  const token = hmacToken(claimsFor('mallory'), RSA_PEM);
  assert.throws(() => verifyToken(token, { 'rsa-1': RSA_PEM }), /algorithm/);
});

test('a token naming an unknown kid is rejected without key fallback', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice'), keyPair, { kid: 'does-not-exist' });
  assert.throws(() => verifyToken(token, rsaKeySet(keyPair)), /kid/);
});

test('a token without a kid is rejected', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice'), keyPair, { kid: undefined });
  assert.throws(() => verifyToken(token, rsaKeySet(keyPair)), /key id/);
});

test('an RS256 token cannot be verified against an EC key', () => {
  const rsa = makeKeyPair('rsa');
  rsa.kid = 'rsa-1';
  const ec = makeKeyPair('ec');
  const token = signToken(claimsFor('alice'), rsa);
  assert.throws(() => verifyToken(token, { 'rsa-1': ec.publicPem }), /key type/);
});

test('a token whose nbf is more than 30 seconds in the future is rejected', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const nowSec = Math.floor(Date.now() / 1000);
  const claims = claimsFor('alice', { nbf: nowSec + 3600 });
  const token = signToken(claims, keyPair);
  assert.throws(() => verifyToken(token, rsaKeySet(keyPair)), /not yet valid/);
});

test('the 30 second clock skew allows a marginally future nbf', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const nowMs = Date.now();
  const nowSec = Math.floor(nowMs / 1000);
  const claims = claimsFor('alice', { nbf: nowSec + 10 });
  const token = signToken(claims, keyPair);
  assert.equal(verifyToken(token, rsaKeySet(keyPair), { now: nowMs }).sub, 'alice');
});

test('a token whose exp equals the current instant is expired', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const nowMs = 1_700_000_000_000;
  const nowSec = Math.floor(nowMs / 1000);
  const claims = { ...claimsFor('alice'), exp: nowSec };
  const token = signToken(claims, keyPair);
  assert.throws(() => verifyToken(token, rsaKeySet(keyPair), { now: nowMs }), /expired/);
});

test('a tampered signature is rejected', () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice'), keyPair);
  const parts = token.split('.');
  const tampered = `${parts[0]}.${parts[1]}.${b64url('not-the-signature')}`;
  assert.throws(() => verifyToken(tampered, rsaKeySet(keyPair)), /signature/);
});

test('audience must be an array containing an exact match', () => {
  assert.equal(checkAudience({ aud: ['svc-api-internal'] }, 'svc-api'), false);
  assert.equal(checkAudience({ aud: ['svc-api'] }, 'svc-api'), true);
  assert.equal(checkAudience({ aud: 'svc-api' }, 'svc-api'), false);
  assert.equal(checkAudience({}, 'svc-api'), false);
});

test('scopes are space separated and matched character for character', () => {
  assert.equal(checkScopes({ scope: 'repo:read admin:read' }, ['admin:read']), true);
  assert.equal(checkScopes({ scope: 'repo:read' }, ['repo:readwrite']), false);
  assert.equal(checkScopes({ scope: 'repo:read,repo:write' }, ['repo:write']), false);
});
