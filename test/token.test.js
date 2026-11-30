'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const { loadPolicy } = require('../lib/policy/load');
const { verifyToken, checkAudience, checkScopes } = require('../lib/token/verify');
const { makeKeyPair, signToken, claimsFor } = require('./helpers');

const POLICIES = path.join(__dirname, '..', 'testdata', 'policies.json');
const KEYS = path.join(__dirname, '..', 'testdata', 'keys');

test('a valid RS256 token verifies and keeps its claims', () => {
  const policy = loadPolicy(POLICIES, KEYS);
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice', { scope: 'repo:read' }), keyPair);

  const claims = verifyToken(token, { 'rsa-1': keyPair.publicPem });
  assert.equal(claims.sub, 'alice');
  assert.equal(claims.scope, 'repo:read');
});

test('checkAudience accepts an audience present in the token', () => {
  assert.equal(checkAudience({ aud: ['svc-api', 'other'] }, 'svc-api'), true);
});

test('checkScopes accepts a required scope that is present', () => {
  assert.equal(checkScopes({ scope: 'repo:read' }, ['repo:read']), true);
});
