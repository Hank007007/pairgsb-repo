'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { DecisionCache } = require('../lib/decision/cache');

test('a stored decision is returned for the same key', () => {
  const cache = new DecisionCache({ maxEntries: 8, ttlMs: 60000 });
  const key = 'route:subject';
  assert.equal(cache.get(key), null);
  cache.set(key, 'allow');
  assert.equal(cache.get(key), 'allow');
});
