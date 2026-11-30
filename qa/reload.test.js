'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const { PolicyStore } = require('../lib/policy/store');
const { DecisionCache } = require('../lib/decision/cache');

const KEYS_DIR = path.join(__dirname, '..', 'testdata', 'keys');

const POLICY_DOCUMENT = {
  version: 1,
  keys: { 'rsa-1': 'rsa-test.pub.pem', 'ec-1': 'ec-test.pub.pem' },
  routes: [
    {
      id: 'ping',
      prefix: '/v1/ping',
      method: 'GET',
      scopes: [],
      audience: 'svc-api',
    },
  ],
};

function tempStore(cache) {
  const file = path.join(
    fs.mkdtempSync(path.join(os.tmpdir(), 'proxyauth-')),
    'policies.json',
  );
  fs.writeFileSync(file, JSON.stringify(POLICY_DOCUMENT));
  return { file, store: new PolicyStore(file, KEYS_DIR, cache) };
}

test('a successful reload increments the version and clears the cache', () => {
  const cache = new DecisionCache();
  const { file, store } = tempStore(cache);
  assert.equal(store.current.version, 1);

  cache.set('stale-key', 'allow', 0);
  assert.equal(cache.size, 1);

  store.reload();
  assert.equal(store.current.version, 2);
  assert.equal(cache.size, 0);

  fs.rmSync(path.dirname(file), { recursive: true, force: true });
});

test('a failed reload keeps the previous policy and version', () => {
  const cache = new DecisionCache();
  const { file, store } = tempStore(cache);
  store.reload();
  assert.equal(store.current.version, 2);

  fs.writeFileSync(file, '{ this is not valid json');
  assert.throws(() => store.reload(), /not valid JSON/);
  assert.equal(store.current.version, 2);
  assert.equal(store.current.routes.length, 1);

  fs.rmSync(path.dirname(file), { recursive: true, force: true });
});

test('the version component moves cache keys across reloads', () => {
  const cache = new DecisionCache();
  const fields = { sub: 'alice', scopes: ['admin:read'], routeId: 'r', method: 'GET' };
  const before = cache.cacheKey({ ...fields, version: 1 });
  const after = cache.cacheKey({ ...fields, version: 2 });
  assert.notEqual(before, after);
});
