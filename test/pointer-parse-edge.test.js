import test from 'node:test';
import assert from 'node:assert/strict';

import { parsePointer, decodeSegment, segmentToIndex, PointerError } from '../src/pointer/parse.js';

test('§2.2 decoding is a single left-to-right scan, ~1 before ~0', () => {
  assert.equal(decodeSegment('~01'), '~1');
  assert.equal(decodeSegment('~010'), '~10');
  assert.equal(decodeSegment('~00'), '~0');
  assert.equal(decodeSegment('~10'), '/0');
  assert.equal(decodeSegment('~1'), '/');
  assert.equal(decodeSegment('~0'), '~');
  assert.deepEqual(parsePointer('/spec/~01/key'), ['spec', '~1', 'key']);
  assert.deepEqual(parsePointer('/spec/limits/~0draft/~1~1'), [
    'spec',
    'limits',
    '~draft',
    '//',
  ]);
});

test('§2.1/§2.3 a decoded slash never introduces a new segment boundary', () => {
  assert.deepEqual(parsePointer('/spec/a~1b'), ['spec', 'a/b']);
  assert.deepEqual(parsePointer('/x~0y~1z'), ['x~y/z']);
});

test('§2.1 illegal escapes are syntax errors, never left as literal tildes', () => {
  for (const pointer of ['/s/~2', '/s/~~', '/s/abc~', '/~3', '/a/~~/b']) {
    assert.throws(() => parsePointer(pointer), PointerError);
  }
  for (const token of ['~2', '~~', 'abc~', '~']) {
    assert.throws(() => decodeSegment(token), PointerError);
  }
});

test('§4 parse errors carry the offending pointer and token as context', () => {
  try {
    parsePointer('/s/~2');
    assert.fail('expected PointerError');
  } catch (error) {
    assert.equal(error.name, 'PointerError');
    assert.equal(error.pointer, '/s/~2');
    assert.equal(error.token, '~2');
  }
});

test('§3.1 segmentToIndex only accepts canonical decimal digit strings', () => {
  assert.equal(segmentToIndex('0'), 0);
  assert.equal(segmentToIndex('123'), 123);
  for (const bad of ['01', '007', '+1', '-1', '1e0', '1.0', '0x1', ' 1', '1 ', '', '-']) {
    assert.throws(() => segmentToIndex(bad), PointerError, `should reject "${bad}"`);
  }
});

test('§3.1 indices beyond the safe integer range are rejected', () => {
  assert.throws(() => segmentToIndex('9007199254740992'), PointerError);
});

test('§3.3 the empty segment is a valid object key but not an array index', () => {
  assert.deepEqual(parsePointer(''), []);
  assert.deepEqual(parsePointer('/'), ['']);
  assert.deepEqual(parsePointer('/a/'), ['a', '']);
  assert.throws(() => segmentToIndex(''), PointerError);
});

test('§1 pointers not starting with a slash are invalid', () => {
  assert.throws(() => parsePointer('a/b'), PointerError);
});
