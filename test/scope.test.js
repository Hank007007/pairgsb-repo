'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { assertSafeKey } = require('../src/keys/scope');

test('assertSafeKey accepts an ordinary key', () => {
  assert.strictEqual(assertSafeKey('session:9f3'), 'session:9f3');
});
