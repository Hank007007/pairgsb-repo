import test from 'node:test';
import assert from 'node:assert/strict';

import { validatePattern } from '../lib/validate.js';

test('accepts static, parameter and wildcard patterns', () => {
  assert.equal(validatePattern('/'), true);
  assert.equal(validatePattern('/health'), true);
  assert.equal(validatePattern('/users/:id'), true);
  assert.equal(validatePattern('/users/:id/posts/:postId'), true);
  assert.equal(validatePattern('/files/*rest'), true);
  assert.equal(validatePattern('/files/'), true);
});

test('rejects patterns that do not start at the root', () => {
  assert.equal(validatePattern('users/:id'), false);
  assert.equal(validatePattern(''), false);
});

test('rejects a wildcard that is not the final segment', () => {
  assert.equal(validatePattern('/files/*rest/edit'), false);
});

test('rejects a repeated capture name', () => {
  assert.equal(validatePattern('/users/:id/:id'), false);
});

test('rejects a malformed capture token', () => {
  assert.equal(validatePattern('/users/:'), false);
  assert.equal(validatePattern('/users/:1id'), false);
  assert.equal(validatePattern('/files/*'), false);
});

test('rejects query markers inside a pattern', () => {
  assert.equal(validatePattern('/search?q=1'), false);
  assert.equal(validatePattern('/page#top'), false);
});

test('rejects empty interior segments', () => {
  assert.equal(validatePattern('/users//posts'), false);
});
