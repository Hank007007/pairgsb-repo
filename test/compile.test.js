import test from 'node:test';
import assert from 'node:assert/strict';

import { compilePattern } from '../lib/compile.js';

test('compiles a literal path into an anchored expression', () => {
  const { regexp, keys } = compilePattern('/health/status');
  assert.equal(keys.length, 0);
  assert.match('/health/status', regexp);
  assert.doesNotMatch('/health/status/extra', regexp);
});

test('compiles a parameter segment and exposes its name', () => {
  const { regexp, keys } = compilePattern('/users/:id');
  const match = regexp.exec('/users/42');
  assert.ok(match);
  assert.deepEqual(keys, [{ name: 'id', kind: 'param' }]);
  assert.equal(match[1], '42');
});

test('compiles a trailing wildcard and exposes its name', () => {
  const { regexp, keys } = compilePattern('/files/*rest');
  const match = regexp.exec('/files/docs/readme.txt');
  assert.ok(match);
  assert.deepEqual(keys, [{ name: 'rest', kind: 'wildcard' }]);
  assert.equal(match[1], 'docs/readme.txt');
});

test('a wildcard may capture an empty remainder', () => {
  const { regexp } = compilePattern('/files/*rest');
  const match = regexp.exec('/files/');
  assert.ok(match);
  assert.equal(match[1], '');
});

test('the root pattern matches only the root path', () => {
  const { regexp } = compilePattern('/');
  assert.match('/', regexp);
  assert.doesNotMatch('/health', regexp);
});
