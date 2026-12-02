import test from 'node:test';
import assert from 'node:assert/strict';

import { runAll } from '../src/patch/atomic.js';
import { sync } from '../src/service/sync.js';

test('§7.1 a failing op rolls the whole transaction back', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [
    { op: 'replace', path: '/spec/mode', value: 'fast' },
    { op: 'remove', path: '/spec/missing' },
  ]);
  assert.equal(result.ok, false);
  assert.equal(result.error.name, 'PatchError');
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
});

test('§7.1 rollback also restores array mutations from earlier ops', () => {
  const doc = { hosts: ['a', 'b'] };
  const result = runAll(doc, [
    { op: 'add', path: '/hosts/0', value: 'z' },
    { op: 'remove', path: '/hosts/missing' },
  ]);
  assert.equal(result.ok, false);
  assert.deepEqual(doc, { hosts: ['a', 'b'] });
});

test('§6.3 a test sees values written by earlier ops in the same patch', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [
    { op: 'replace', path: '/spec/mode', value: 'fast' },
    { op: 'test', path: '/spec/mode', value: 'fast' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
});

test('§6.3 a test against a stale expected value fails and rolls back', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [
    { op: 'replace', path: '/spec/mode', value: 'fast' },
    { op: 'test', path: '/spec/mode', value: 'slow' },
  ]);
  assert.equal(result.ok, false);
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
});

test('§7.1 success returns the committed document without mutating the input', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [{ op: 'replace', path: '/spec/mode', value: 'fast' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
  assert.notEqual(result.document, doc);
});

test('§7.2 sync never persists when authorization fails and the document stays intact', () => {
  const doc = { spec: { mode: 'slow' } };
  const persisted = [];
  const result = sync({
    document: doc,
    patch: [
      { op: 'replace', path: '/spec/mode', value: 'fast' },
      { op: 'remove', path: '/specXxx/secret' },
    ],
    policy: { writableRoots: ['/spec'] },
    persist: (next) => persisted.push(next),
  });
  assert.equal(result.ok, false);
  assert.equal(persisted.length, 0);
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
});
