import test from 'node:test';
import assert from 'node:assert/strict';

import { isAllowed, createGuard } from '../src/policy/guard.js';

const roots = ['/spec'];

test('§5.2 authorization matches whole segments, not text prefixes', () => {
  assert.equal(isAllowed('/spec/mode', roots), true);
  assert.equal(isAllowed('/spec', roots), true);
  assert.equal(isAllowed('/specXxx/secret', roots), false);
  assert.equal(isAllowed('/spec-extra/pw', roots), false);
});

test('§5.4 a decoded slash inside one segment does not create a hierarchy level', () => {
  assert.equal(isAllowed('/spec~1admin/pw', roots), false);
  assert.equal(isAllowed('/spec~1x', roots), false);
  assert.equal(isAllowed('/spec/~1x', roots), true);
});

test('§5.4 escaped tildes are decoded before the segment comparison', () => {
  assert.equal(isAllowed('/spec/~0draft', ['/spec/~0draft']), true);
  assert.equal(isAllowed('/spec/~0draft', ['/spec/draft']), false);
});

test('§5.3 default deny: empty roots allow nothing, bad pointers are denied', () => {
  assert.equal(isAllowed('/spec/mode', []), false);
  assert.equal(isAllowed('/spec/~2', roots), false);
  assert.equal(isAllowed(42, roots), false);
});

test('§5.1 assertPatch rejects the first unauthorized target and from path', () => {
  const guard = createGuard({ writableRoots: roots });
  assert.throws(() =>
    guard.assertPatch([{ op: 'replace', path: '/specXxx/secret', value: 1 }]),
  );
  assert.throws(() =>
    guard.assertPatch([{ op: 'move', from: '/spec~1admin/pw', path: '/spec/pw' }]),
  );
  assert.doesNotThrow(() =>
    guard.assertPatch([
      { op: 'add', path: '/spec/mode', value: 'fast' },
      { op: 'move', from: '/spec/mode', path: '/spec/backup' },
    ]),
  );
});
