'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { normalizePath, segments, isUnder } = require('../src/authz/path');

test('normalizePath trims surrounding slashes and whitespace', () => {
  assert.equal(normalizePath('  body/2/section/14  '), 'body/2/section/14');
  assert.equal(normalizePath('/body/2/'), 'body/2');
  assert.equal(normalizePath(''), '');
});

test('segments splits a path into its non-empty segments', () => {
  assert.deepEqual(segments('body/2/section/14'), ['body', '2', 'section', '14']);
  assert.deepEqual(segments('/body/2/'), ['body', '2']);
  assert.deepEqual(segments(''), []);
});

test('isUnder accepts a node inside a subtree', () => {
  assert.equal(isUnder('body/2', 'body/2/section/14/paragraph/3'), true);
});

test('isUnder accepts the node itself', () => {
  assert.equal(isUnder('body/2/section/14', 'body/2/section/14'), true);
});

test('isUnder rejects a node in a sibling subtree', () => {
  assert.equal(isUnder('body/2/section/14', 'body/2/section/15'), false);
  assert.equal(isUnder('body/3', 'body/2/section/14'), false);
});
