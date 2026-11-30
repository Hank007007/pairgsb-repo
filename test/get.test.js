'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { handle } = require('../src/api/handler');

test('handle returns the value of a get', async () => {
  const upstream = {
    async send() {
      return Buffer.from('$5\r\nalice\r\n', 'utf8');
    },
  };

  const res = await handle(
    { tenant: 'acme', body: '{"op":"get","key":"session:9f3"}' },
    upstream,
  );

  assert.strictEqual(res.status, 200);
  assert.strictEqual(res.body.ok, true);
  assert.strictEqual(res.body.data, 'alice');
});
