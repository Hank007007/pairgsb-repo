'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { parseResponse } = require('../src/http/response');
const { isStorable } = require('../src/cache/policy');

test('isStorable rejects a response marked no-cache', () => {
  const resp = parseResponse({
    status: 200,
    headers: ['Date: Mon, 01 Dec 2025 10:00:00 GMT', 'Cache-Control: no-cache'],
    body: 'x',
  });
  assert.strictEqual(isStorable(resp, { method: 'GET', headers: {} }), false);
});
