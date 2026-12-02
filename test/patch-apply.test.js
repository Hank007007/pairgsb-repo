import test from 'node:test';
import assert from 'node:assert/strict';

import { applyPatch } from '../src/patch/apply.js';

test('add inserts a new object member', () => {
  const result = applyPatch({ spec: {} }, [{ op: 'add', path: '/spec/mode', value: 'fast' }]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('replace overwrites an existing member', () => {
  const result = applyPatch({ spec: { mode: 'slow' } }, [
    { op: 'replace', path: '/spec/mode', value: 'fast' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('remove deletes an existing member', () => {
  const result = applyPatch({ spec: { mode: 'fast', retries: 3 } }, [
    { op: 'remove', path: '/spec/retries' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});

test('add inserts into an array at a numeric index', () => {
  const result = applyPatch({ spec: { hosts: ['a', 'c'] } }, [
    { op: 'add', path: '/spec/hosts/1', value: 'b' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.spec.hosts, ['a', 'b', 'c']);
});

test('replace overwrites an array element', () => {
  const result = applyPatch({ spec: { hosts: ['a', 'b'] } }, [
    { op: 'replace', path: '/spec/hosts/0', value: 'z' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.spec.hosts, ['z', 'b']);
});

test('a patch with several flat operations runs in order', () => {
  const result = applyPatch({ spec: { mode: 'slow' } }, [
    { op: 'add', path: '/spec/retries', value: 2 },
    { op: 'replace', path: '/spec/mode', value: 'fast' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast', retries: 2 } });
});

test('a missing target path is reported as an error', () => {
  const result = applyPatch({ spec: {} }, [{ op: 'remove', path: '/spec/missing' }]);
  assert.equal(result.ok, false);
  assert.ok(result.error instanceof Error);
});

test('an unknown operation name is reported as an error', () => {
  const result = applyPatch({ spec: {} }, [{ op: 'merge', path: '/spec' }]);
  assert.equal(result.ok, false);
});

test('a test operation that matches leaves the document unchanged', () => {
  const result = applyPatch({ spec: { mode: 'fast' } }, [
    { op: 'test', path: '/spec/mode', value: 'fast' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document, { spec: { mode: 'fast' } });
});
