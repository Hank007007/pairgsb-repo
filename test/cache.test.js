'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { DecisionCache } = require('../src/gateway/cache');

test('a decision written to the cache can be read back', () => {
  const cache = new DecisionCache();
  const decision = { allowed: true, role: 'editor', requiredRole: 'editor' };

  cache.set('u-1', 'doc-1', decision);
  assert.deepEqual(cache.get('u-1', 'doc-1'), decision);
  assert.equal(cache.size, 1);
});

test('an empty cache misses', () => {
  const cache = new DecisionCache();
  assert.equal(cache.get('u-1', 'doc-1'), null);
});

test('clearing the cache removes every entry', () => {
  const cache = new DecisionCache();
  cache.set('u-1', 'doc-1', { allowed: true });
  cache.set('u-2', 'doc-2', { allowed: false });
  cache.clear();
  assert.equal(cache.size, 0);
});
