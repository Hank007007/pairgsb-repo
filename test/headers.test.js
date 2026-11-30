'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { normalizeValue } = require('../src/http/headers');

test('normalizeValue trims surrounding spaces', () => {
  assert.strictEqual(normalizeValue('   gzip  '), 'gzip');
});
