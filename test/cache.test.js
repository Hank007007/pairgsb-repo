import test from 'node:test';
import assert from 'node:assert/strict';

import { createDekfence } from '../src/index.js';
import { DekCache } from '../src/cache/dek-cache.js';

const ctx = { tenant: 'acme', purpose: 'billing', field: 'card_last4' };

test('reuses one DEK for repeated seals under the same context', async () => {
  const app = createDekfence();
  app.createKek('kek-main');

  let generated = 0;
  const original = app.kms.generateDataKey.bind(app.kms);
  app.kms.generateDataKey = (kekId) => {
    generated += 1;
    return original(kekId);
  };

  const first = await app.seal({ kekId: 'kek-main', context: ctx, plaintext: 'a' });
  const second = await app.seal({ kekId: 'kek-main', context: ctx, plaintext: 'b' });
  assert.notEqual(first, second);
  assert.equal(generated, 1);
  assert.equal(app.provider.cache.size, 1);
});

test('concurrent seals for one context share a single unwrap', async () => {
  const app = createDekfence();
  app.createKek('kek-main');

  let generated = 0;
  const original = app.kms.generateDataKey.bind(app.kms);
  app.kms.generateDataKey = (kekId) => {
    generated += 1;
    return original(kekId);
  };

  await Promise.all(
    Array.from({ length: 25 }, (_, i) =>
      app.seal({ kekId: 'kek-main', context: ctx, plaintext: `value-${i}` })
    )
  );
  assert.equal(generated, 1);
  assert.equal(app.provider.cache.size, 1);
});

test('LRU eviction keeps the cache bounded', () => {
  const cache = new DekCache({ capacity: 3 });
  for (let i = 0; i < 5; i += 1) {
    cache.set(`k${i}`, { i });
  }
  assert.equal(cache.size, 3);
  assert.equal(cache.has('k0'), false);
  assert.equal(cache.has('k4'), true);
});

test('get refreshes recency', () => {
  const cache = new DekCache({ capacity: 2 });
  cache.set('a', {});
  cache.set('b', {});
  cache.get('a');
  cache.set('c', {});
  assert.equal(cache.has('a'), true);
  assert.equal(cache.has('b'), false);
  assert.equal(cache.has('c'), true);
});

test('cache keys are stable and do not expose DEK identity', () => {
  const cache = new DekCache();
  const key = cache.cacheKey({ kekId: 'kek-main', keyVersion: 2 });
  assert.equal(key, cache.cacheKey({ kekId: 'kek-main', keyVersion: 2 }));
  assert.notEqual(key, cache.cacheKey({ kekId: 'kek-main', keyVersion: 3 }));
  assert.equal(key.length, 43);
});

test('a re-created provider starts with an empty cache', async () => {
  const app = createDekfence();
  app.createKek('kek-main');
  await app.seal({ kekId: 'kek-main', context: ctx, plaintext: 'a' });
  assert.equal(app.provider.cache.size, 1);

  const restarted = createDekfence({ keyStore: app.kms.store });
  assert.equal(restarted.provider.cache.size, 0);
});
