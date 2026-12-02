import test from 'node:test';
import assert from 'node:assert/strict';

import { createGuard, isAllowed } from '../src/policy/guard.js';

const roots = ['/spec', '/runtime'];

test('a path under a writable root is allowed', () => {
  assert.equal(isAllowed('/spec/mode', roots), true);
  assert.equal(isAllowed('/spec', roots), true);
});

test('a nested path under a writable root is allowed', () => {
  assert.equal(isAllowed('/runtime/limits/cpu', roots), true);
});

test('a path outside every writable root is protected', () => {
  assert.equal(isAllowed('/secrets/token', roots), false);
  assert.equal(isAllowed('/meta', roots), false);
});

test('with no writable roots nothing is allowed', () => {
  assert.equal(isAllowed('/spec/mode', []), false);
});

test('the guard exposes its configured roots', () => {
  const guard = createGuard({ writableRoots: roots });
  assert.deepEqual(guard.roots, roots);
});

test('assertPatch accepts a patch whose targets are all writable', () => {
  const guard = createGuard({ writableRoots: roots });
  assert.doesNotThrow(() =>
    guard.assertPatch([
      { op: 'add', path: '/spec/mode', value: 'fast' },
      { op: 'remove', path: '/runtime/tmp' },
    ]),
  );
});

test('assertPatch rejects a patch touching a protected path', () => {
  const guard = createGuard({ writableRoots: roots });
  assert.throws(() =>
    guard.assertPatch([
      { op: 'add', path: '/spec/mode', value: 'fast' },
      { op: 'add', path: '/secrets/token', value: 'x' },
    ]),
  );
});

test('assertPatch also authorizes the from location of a move', () => {
  const guard = createGuard({ writableRoots: roots });
  assert.throws(() =>
    guard.assertPatch([{ op: 'move', from: '/secrets/token', path: '/spec/token' }]),
  );
});
