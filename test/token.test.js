import assert from 'node:assert/strict';
import test from 'node:test';

import { createStore } from '../src/secret/store.js';
import { createCache } from '../src/secret/cache.js';
import { handleToken } from '../src/api/token.js';

test('token endpoint accepts a valid secret and returns an active result', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const cache = createCache();
  const { clientId, secret } = store.createClient({ slug: 'acme' });

  const response = handleToken({ store, cache, clientId, secret });
  assert.equal(response.status, 200);
  assert.equal(response.body.active, true);
  assert.equal(typeof response.body.versionId, 'string');
});

test('token endpoint rejects a malformed secret', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const cache = createCache();
  const { clientId } = store.createClient({ slug: 'acme' });

  const response = handleToken({ store, cache, clientId, secret: 'bogus' });
  assert.equal(response.status, 401);
  assert.deepEqual(response.body, { error: 'invalid_client' });
});

test('token endpoint rejects an unknown client', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const cache = createCache();
  const { secret } = store.createClient({ slug: 'acme' });

  const response = handleToken({ store, cache, clientId: 'cl_missing', secret });
  assert.equal(response.status, 401);
});

test('token endpoint works when caching is disabled', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId, secret } = store.createClient({ slug: 'acme' });

  const response = handleToken({ store, cache: null, clientId, secret });
  assert.equal(response.status, 200);
});
