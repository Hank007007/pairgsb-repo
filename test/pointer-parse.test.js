import test from 'node:test';
import assert from 'node:assert/strict';

import { parsePointer, decodeSegment, segmentToIndex } from '../src/pointer/parse.js';

test('the empty pointer addresses the root', () => {
  assert.deepEqual(parsePointer(''), []);
});

test('a single leading slash addresses the empty-name member', () => {
  assert.deepEqual(parsePointer('/'), ['']);
});

test('nested pointers split into segments', () => {
  assert.deepEqual(parsePointer('/spec/limits/cpu'), ['spec', 'limits', 'cpu']);
});

test('a trailing slash yields a trailing empty segment', () => {
  assert.deepEqual(parsePointer('/spec/'), ['spec', '']);
});

test('~1 decodes to a slash inside a segment', () => {
  assert.deepEqual(parsePointer('/spec/a~1b'), ['spec', 'a/b']);
  assert.equal(decodeSegment('a~1b'), 'a/b');
});

test('~0 decodes to a tilde inside a segment', () => {
  assert.deepEqual(parsePointer('/spec/a~0b'), ['spec', 'a~b']);
  assert.equal(decodeSegment('a~0b'), 'a~b');
});

test('a segment may contain both escapes', () => {
  assert.deepEqual(parsePointer('/x~0y~1z'), ['x~y/z']);
});

test('non-string pointers are rejected', () => {
  assert.throws(() => parsePointer(null));
  assert.throws(() => parsePointer(7));
});

test('segmentToIndex accepts plain decimal strings', () => {
  assert.equal(segmentToIndex('0'), 0);
  assert.equal(segmentToIndex('12'), 12);
});

test('segmentToIndex rejects negative numbers', () => {
  assert.throws(() => segmentToIndex('-1'));
});
