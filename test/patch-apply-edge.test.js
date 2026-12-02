import test from 'node:test';
import assert from 'node:assert/strict';

import { applyPatch } from '../src/patch/apply.js';

test('§3.1 add supports the "-" append marker on arrays', () => {
  const result = applyPatch({ hosts: ['a', 'b'] }, [
    { op: 'add', path: '/hosts/-', value: 'c' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.hosts, ['a', 'b', 'c']);
});

test('the append marker cannot read, remove or replace an element', () => {
  const doc = { hosts: ['a'] };
  for (const op of [
    { op: 'remove', path: '/hosts/-' },
    { op: 'replace', path: '/hosts/-', value: 'z' },
  ]) {
    const result = applyPatch(doc, [op]);
    assert.equal(result.ok, false);
    assert.match(result.error.message, /integer/);
  }
});

test('§6.1 move within one array shifts the later landing position down by one', () => {
  const result = applyPatch({ h: ['a', 'b', 'c', 'd'] }, [
    { op: 'move', from: '/h/0', path: '/h/2' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.h, ['b', 'a', 'c', 'd']);
});

test('§6.1 a backwards move within the same array needs no index adjustment', () => {
  const result = applyPatch({ h: ['a', 'b', 'c', 'd'] }, [
    { op: 'move', from: '/h/3', path: '/h/1' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.h, ['a', 'd', 'b', 'c']);
});

test('§6.1 move with the append marker lands after every remaining element', () => {
  const result = applyPatch({ h: ['a', 'b', 'c'] }, [
    { op: 'move', from: '/h/0', path: '/h/-' },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(result.document.h, ['b', 'c', 'a']);
});

test('§6.1 moving a value into itself or a descendant is rejected', () => {
  const doc = { spec: { nested: { a: 1 } } };
  const same = applyPatch(doc, [
    { op: 'move', from: '/spec/nested', path: '/spec/nested' },
  ]);
  assert.equal(same.ok, false);
  const intoChild = applyPatch(doc, [
    { op: 'move', from: '/spec/nested', path: '/spec/nested/a' },
  ]);
  assert.equal(intoChild.ok, false);
  assert.deepEqual(doc, { spec: { nested: { a: 1 } } });

  const sameArrayIndex = applyPatch({ h: ['a', 'b', 'c'] }, [
    { op: 'move', from: '/h/1', path: '/h/1' },
  ]);
  assert.equal(sameArrayIndex.ok, false);
});

test('§6.2 copy deep-clones nested subtrees so copy and source stay isolated', () => {
  const doc = { src: { nested: { v: 1, list: [1, 2] } } };
  const result = applyPatch(doc, [
    { op: 'copy', from: '/src', path: '/dst' },
    { op: 'replace', path: '/dst/nested/v', value: 99 },
  ]);
  assert.equal(result.ok, true);
  assert.deepEqual(doc.src, { nested: { v: 1, list: [1, 2] } });
  assert.deepEqual(result.document.dst, { nested: { v: 99, list: [1, 2] } });
});

test('§6.3 a failing test fails the patch, including via applyPatch directly', () => {
  const result = applyPatch({ a: 1 }, [{ op: 'test', path: '/a', value: 2 }]);
  assert.equal(result.ok, false);
  assert.equal(result.error.name, 'PatchError');
});

test('§6.3 test uses deep equality against the current document state', () => {
  const result = applyPatch({ a: { b: [1, 2] } }, [
    { op: 'test', path: '/a', value: { b: [1, 2] } },
  ]);
  assert.equal(result.ok, true);
  const mismatch = applyPatch({ a: { b: [1, 2] } }, [
    { op: 'test', path: '/a', value: { b: [1, 3] } },
  ]);
  assert.equal(mismatch.ok, false);
});

test('array index forms such as 01, +1, 1e0 and 1.0 are rejected during execution', () => {
  const doc = { hosts: ['a', 'b'] };
  for (const path of ['/hosts/01', '/hosts/+1', '/hosts/1e0', '/hosts/1.0', '/hosts/ 1']) {
    const result = applyPatch(doc, [{ op: 'remove', path }]);
    assert.equal(result.ok, false, `path ${path} should be rejected`);
  }
  assert.deepEqual(doc, { hosts: ['a', 'b'] });
});
