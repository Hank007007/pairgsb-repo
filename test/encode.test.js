'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { byteLen } = require('../src/wire/encode');

test('byteLen reports UTF-8 byte length for ASCII', () => {
  assert.strictEqual(byteLen('GET'), 3);
  assert.strictEqual(byteLen('session:9f3'), 11);
});
