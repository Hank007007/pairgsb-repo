'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const { loadPolicy } = require('../lib/policy/load');
const { DecisionCache } = require('../lib/decision/cache');
const { handleAuthz } = require('../lib/server/handler');
const { makeKeyPair, signToken, claimsFor } = require('./helpers');

const POLICIES = path.join(__dirname, '..', 'testdata', 'policies.json');
const KEYS = path.join(__dirname, '..', 'testdata', 'keys');

function buildStore(keyPair) {
  const policy = loadPolicy(POLICIES, KEYS);
  return { current: { ...policy, keys: { 'rsa-1': keyPair.publicPem } } };
}

test('a valid token for the ping route is allowed', async () => {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  const token = signToken(claimsFor('alice'), keyPair);

  const result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token },
    store: buildStore(keyPair),
    cache: new DecisionCache(),
  });

  assert.equal(result.status, 200);
  assert.equal(result.decision, 'allow');
  assert.equal(result.headers['X-User-Id'], 'alice');
});
