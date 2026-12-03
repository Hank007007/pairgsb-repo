import assert from 'node:assert/strict';
import test from 'node:test';

import { createStore } from '../src/secret/store.js';
import { assertClientActive, rotate } from '../src/secret/rotate.js';
import { verifySecret } from '../src/secret/verify.js';

const OVERLAP_MS = 60_000;

test('rotation returns a new secret that is usable immediately', () => {
  let clock = 1_000;
  const store = createStore({ pepper: 'test-pepper', now: () => clock });
  const { clientId } = store.createClient({ slug: 'acme' });

  const rotated = rotate({ store, clientId });

  const result = verifySecret({
    store,
    clientId,
    secret: rotated.secret,
    now: clock,
    overlapMs: OVERLAP_MS,
  });
  assert.equal(result.ok, true);
});

test('rotation keeps the previous secret valid during the overlap window', () => {
  let clock = 10_000;
  const store = createStore({ pepper: 'test-pepper', now: () => clock });
  const { clientId, secret: original } = store.createClient({ slug: 'acme' });

  rotate({ store, clientId, now: clock });

  const during = verifySecret({
    store,
    clientId,
    secret: original,
    now: clock + 1_000,
    overlapMs: OVERLAP_MS,
  });
  assert.equal(during.ok, true);
});

test('the retired version carries its own rotatedAt', () => {
  let clock = 5_000;
  const store = createStore({ pepper: 'test-pepper', now: () => clock });
  const { clientId } = store.createClient({ slug: 'acme' });

  clock = 20_000;
  rotate({ store, clientId, now: clock });

  const retired = store
    .listVersions(clientId)
    .find((version) => version.status === 'retiring');
  assert.ok(retired);
  assert.equal(retired.rotatedAt, 20_000);
});

test('rotation issues exactly one new active version', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId } = store.createClient({ slug: 'acme' });

  rotate({ store, clientId });

  const active = store.listVersions(clientId).filter((version) => version.status === 'active');
  assert.equal(active.length, 1);
});

test('assertClientActive accepts an active client', () => {
  const store = createStore({ pepper: 'test-pepper' });
  const { clientId } = store.createClient({ slug: 'acme' });

  const client = store.getClient(clientId);
  assert.equal(assertClientActive(client), client);
});
