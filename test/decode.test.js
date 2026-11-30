'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { decodeReply } = require('../src/wire/decode');

test('decodeReply decodes a single bulk string', () => {
  const replies = decodeReply(Buffer.from('$3\r\nfoo\r\n', 'utf8'));
  assert.strictEqual(replies[0].value, 'foo');
});
