'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { requiredRoleFor, roleAtLeast } = require('../src/authz/ops');

test('each operation type has a documented minimum role', () => {
  assert.equal(requiredRoleFor('view'), 'viewer');
  assert.equal(requiredRoleFor('comment'), 'commenter');
  assert.equal(requiredRoleFor('insert'), 'editor');
  assert.equal(requiredRoleFor('delete'), 'editor');
  assert.equal(requiredRoleFor('setAttr'), 'editor');
  assert.equal(requiredRoleFor('setRole'), 'owner');
  assert.equal(requiredRoleFor('not-a-real-op'), null);
});

test('roleAtLeast compares along the role ladder', () => {
  assert.equal(roleAtLeast('editor', 'editor'), true);
  assert.equal(roleAtLeast('owner', 'editor'), true);
  assert.equal(roleAtLeast('commenter', 'editor'), false);
  assert.equal(roleAtLeast(null, 'viewer'), false);
});
