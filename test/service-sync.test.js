import test from 'node:test';
import assert from 'node:assert/strict';

import { sync } from '../src/service/sync.js';

const policy = { writableRoots: ['/spec', '/runtime'] };

test('sync applies an authorized patch and persists the result', () => {
  const doc = { spec: { mode: 'slow' }, meta: { rev: 1 } };
  const persisted = [];
  const result = sync({
    document: doc,
    patch: [{ op: 'replace', path: '/spec/mode', value: 'fast' }],
    policy,
    persist: (next) => persisted.push(next),
  });

  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' }, meta: { rev: 1 } });
  assert.equal(persisted.length, 1);
  assert.deepEqual(persisted[0], { spec: { mode: 'fast' }, meta: { rev: 1 } });
});

test('sync refuses a patch that touches a protected path', () => {
  const doc = { spec: { mode: 'slow' }, meta: { rev: 1 } };
  const persisted = [];
  const result = sync({
    document: doc,
    patch: [{ op: 'replace', path: '/meta/rev', value: 2 }],
    policy,
    persist: (next) => persisted.push(next),
  });

  assert.equal(result.ok, false);
  assert.equal(persisted.length, 0);
  assert.deepEqual(doc, { spec: { mode: 'slow' }, meta: { rev: 1 } });
});

test('sync does not persist when the patch itself fails', () => {
  const doc = { spec: { mode: 'slow' } };
  const persisted = [];
  const result = sync({
    document: doc,
    patch: [{ op: 'remove', path: '/spec/missing' }],
    policy,
    persist: (next) => persisted.push(next),
  });

  assert.equal(result.ok, false);
  assert.equal(persisted.length, 0);
});

test('sync works without a persistence callback', () => {
  const doc = { runtime: { workers: 1 } };
  const result = sync({
    document: doc,
    patch: [{ op: 'replace', path: '/runtime/workers', value: 4 }],
    policy,
  });
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { runtime: { workers: 4 } });
});
