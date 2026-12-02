import test from 'node:test';
import assert from 'node:assert/strict';

import { runAll } from '../src/patch/atomic.js';

test('a successful patch returns the updated document', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [{ op: 'replace', path: '/spec/mode', value: 'fast' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('a patch that fails validation leaves the document untouched', () => {
  const doc = { spec: { mode: 'slow' } };
  const result = runAll(doc, [{ op: 'remove', path: '/spec/missing' }]);
  assert.equal(result.ok, false);
  assert.deepEqual(doc, { spec: { mode: 'slow' } });
});

test('test operations are checked against the document', () => {
  const doc = { spec: { mode: 'fast' } };
  const result = runAll(doc, [{ op: 'test', path: '/spec/mode', value: 'fast' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('a move between containers relocates the value', () => {
  const doc = { spec: { a: 1, b: 2 } };
  const result = runAll(doc, [{ op: 'move', from: '/spec/a', path: '/spec/c' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { b: 2, c: 1 } });
});

test('a copy duplicates a scalar value', () => {
  const doc = { spec: { a: 'x' } };
  const result = runAll(doc, [{ op: 'copy', from: '/spec/a', path: '/spec/b' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { a: 'x', b: 'x' } });
});

test('the empty patch is a no-op', () => {
  const doc = { spec: { mode: 'fast' } };
  const result = runAll(doc, []);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('a non-array patch is rejected', () => {
  const result = runAll({}, { op: 'add', path: '/a', value: 1 });
  assert.equal(result.ok, false);
});
