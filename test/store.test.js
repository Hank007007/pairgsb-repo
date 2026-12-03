import assert from 'node:assert/strict';
import test from 'node:test';

import { createStore } from '../src/secret/store.js';

test('createClient issues a formatted secret and stores the lookup prefix', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId, secret } = store.createClient({ slug: 'acme' });

  assert.match(clientId, /^cl_[0-9a-f]+$/);
  assert.match(secret, /^sr_prod_acme_[0-9a-f]+$/);

  const client = store.getClient(clientId);
  assert.equal(client.status, 'active');

  const versions = store.listVersions(clientId);
  assert.equal(versions.length, 1);
  assert.equal(versions[0].status, 'active');
  assert.equal(versions[0].lookup, 'sr_prod_acme');
  assert.equal(typeof versions[0].digest, 'string');
  assert.equal(versions[0].digest.startsWith(secret), false);
});

test('getClient returns null for an unknown client id', () => {
  const store = createStore({ pepper: 'test-pepper' });
  assert.equal(store.getClient('cl_missing'), null);
  assert.deepEqual(store.listVersions('cl_missing'), []);
});

test('findVersionsByLookup returns the versions sharing a lookup prefix', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId } = store.createClient({ slug: 'acme' });

  const found = store.findVersionsByLookup('sr_prod_acme');
  assert.equal(found.length, 1);
  assert.equal(found[0].clientId, clientId);

  assert.deepEqual(store.findVersionsByLookup('sr_prod_other'), []);
});
