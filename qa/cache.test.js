'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { DecisionCache } = require('../lib/decision/cache');

function keyFields(overrides = {}) {
  return {
    sub: 'alice',
    scopes: ['admin:read'],
    routeId: 'admin-get',
    method: 'GET',
    version: 1,
    ...overrides,
  };
}

test('the cache key covers subject, scope set, route, method and version', () => {
  const cache = new DecisionCache();
  const baseline = cache.cacheKey(keyFields());
  assert.notEqual(baseline, cache.cacheKey(keyFields({ sub: 'bob' })));
  assert.notEqual(baseline, cache.cacheKey(keyFields({ scopes: ['admin:read', 'repo:read'] })));
  assert.notEqual(baseline, cache.cacheKey(keyFields({ routeId: 'admin-any' })));
  assert.notEqual(baseline, cache.cacheKey(keyFields({ method: 'POST' })));
  assert.notEqual(baseline, cache.cacheKey(keyFields({ version: 2 })));
  assert.equal(baseline, cache.cacheKey(keyFields()));
});

test('scope order does not change the cache key', () => {
  const cache = new DecisionCache();
  const one = cache.cacheKey(keyFields({ scopes: ['a', 'b'] }));
  const two = cache.cacheKey(keyFields({ scopes: ['b', 'a'] }));
  assert.equal(one, two);
});

test('a stored decision is served until it expires', () => {
  const cache = new DecisionCache({ allowTtlMs: 60000, denyTtlMs: 10000 });
  const key = cache.cacheKey(keyFields());
  const now = 1000;
  cache.set(key, 'allow', now);
  assert.equal(cache.get(key, now + 59999), 'allow');
  assert.equal(cache.get(key, now + 60000), null);
});

test('deny outcomes expire after at most ten seconds', () => {
  const cache = new DecisionCache({ allowTtlMs: 60000, denyTtlMs: 10000 });
  const key = cache.cacheKey(keyFields());
  const now = 5000;
  cache.set(key, 'deny', now);
  assert.equal(cache.get(key, now + 9999), 'deny');
  assert.equal(cache.get(key, now + 10000), null);
});

test('allow outcomes live longer than deny outcomes', () => {
  const cache = new DecisionCache({ allowTtlMs: 60000, denyTtlMs: 10000 });
  const denyKey = cache.cacheKey(keyFields({ routeId: 'admin-any' }));
  const allowKey = cache.cacheKey(keyFields({ routeId: 'admin-get' }));
  const now = 0;
  cache.set(denyKey, 'deny', now);
  cache.set(allowKey, 'allow', now);
  assert.equal(cache.get(denyKey, now + 11000), null);
  assert.equal(cache.get(allowKey, now + 11000), 'allow');
});

test('clear empties every cached entry', () => {
  const cache = new DecisionCache();
  const key = cache.cacheKey(keyFields());
  cache.set(key, 'allow', 0);
  assert.equal(cache.size, 1);
  cache.clear();
  assert.equal(cache.size, 0);
  assert.equal(cache.get(key, 1000), null);
});

test('the cache is bounded and evicts the oldest entry first', () => {
  const cache = new DecisionCache({ maxEntries: 2, allowTtlMs: 60000 });
  const first = cache.cacheKey(keyFields({ sub: 'one' }));
  const second = cache.cacheKey(keyFields({ sub: 'two' }));
  const third = cache.cacheKey(keyFields({ sub: 'three' }));
  cache.set(first, 'allow', 0);
  cache.set(second, 'allow', 0);
  cache.set(third, 'allow', 0);
  assert.equal(cache.size, 2);
  assert.equal(cache.get(first, 1), null);
  assert.equal(cache.get(second, 1), 'allow');
  assert.equal(cache.get(third, 1), 'allow');
});

test('an expired entry leaves no stale LRU cursor that blocks later eviction', () => {
  const cache = new DecisionCache({ maxEntries: 2, allowTtlMs: 1000 });
  const first = cache.cacheKey(keyFields({ sub: 'one' }));
  const second = cache.cacheKey(keyFields({ sub: 'two' }));
  const third = cache.cacheKey(keyFields({ sub: 'three' }));
  const fourth = cache.cacheKey(keyFields({ sub: 'four' }));

  cache.set(first, 'allow', 0);
  cache.set(second, 'allow', 100);
  assert.equal(cache.get(first, 2000), null);

  cache.set(third, 'allow', 2000);
  assert.equal(cache.size, 2);
  cache.set(fourth, 'allow', 2100);
  assert.equal(cache.size, 2);
  assert.equal(cache.get(third, 2100), 'allow');
  assert.equal(cache.get(fourth, 2100), 'allow');
});
