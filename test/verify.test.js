import assert from 'node:assert/strict';
import test from 'node:test';

import { createStore } from '../src/secret/store.js';
import { verifySecret } from '../src/secret/verify.js';

test('a freshly issued secret verifies', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId, secret } = store.createClient({ slug: 'acme' });

  const result = verifySecret({ store, clientId, secret });
  assert.equal(result.ok, true);
  assert.equal(result.version.clientId, clientId);
});

test('a secret for an unknown client does not verify', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { secret } = store.createClient({ slug: 'acme' });

  const result = verifySecret({ store, clientId: 'cl_missing', secret });
  assert.equal(result.ok, false);
  assert.equal(result.reason, 'unknown-client');
});

test('a malformed secret does not verify', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId } = store.createClient({ slug: 'acme' });

  const result = verifySecret({ store, clientId, secret: 'not-a-secret' });
  assert.equal(result.ok, false);
  assert.equal(result.reason, 'format');
});

test('a secret issued for another client does not verify', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const first = store.createClient({ slug: 'acme' });
  const second = store.createClient({ slug: 'other' });

  const result = verifySecret({ store, clientId: second.clientId, secret: first.secret });
  assert.equal(result.ok, false);
});
