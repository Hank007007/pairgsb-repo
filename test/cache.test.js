import assert from 'node:assert/strict';
import test from 'node:test';

import { createCache } from '../src/secret/cache.js';

test('cache returns a stored value before it expires', () => {
  const cache = createCache({ ttlMs: 1_000 });
  cache.set('k', true, { at: 0, clientId: 'cl_a' });

  assert.equal(cache.get('k', 500), true);
  assert.equal(cache.get('k', 999), true);
});

test('cache drops a value once its ttl has elapsed', () => {
  const cache = createCache({ ttlMs: 1_000 });
  cache.set('k', true, { at: 0 });

  assert.equal(cache.get('k', 1_000), undefined);
  assert.equal(cache.get('k', 5_000), undefined);
});

test('invalidateClient removes exactly the entries owned by that client', () => {
  const cache = createCache({ ttlMs: 10_000 });
  cache.set('a1', true, { at: 0, clientId: 'cl_a' });
  cache.set('a2', false, { at: 0, clientId: 'cl_a' });
  cache.set('b1', true, { at: 0, clientId: 'cl_b' });

  assert.equal(cache.invalidateClient('cl_a'), 2);
  assert.equal(cache.size, 1);
  assert.equal(cache.get('b1', 1), true);
});

test('size reflects live entries', () => {
  const cache = createCache({ ttlMs: 1_000 });
  assert.equal(cache.size, 0);
  cache.set('a', true, { at: 0 });
  cache.set('b', true, { at: 0 });
  assert.equal(cache.size, 2);
  cache.get('a', 2_000);
  assert.equal(cache.size, 1);
});
