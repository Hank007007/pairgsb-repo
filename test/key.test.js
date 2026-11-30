'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { buildKey } = require('../src/cache/key');
const { parseResponse } = require('../src/http/response');

test('buildKey uses only method and target when the response has no Vary', () => {
  const resp = parseResponse({ status: 200, headers: ['Cache-Control: max-age=60'], body: '' });
  const req = { method: 'get', target: '/api/v1/items?page=1', headers: {} };
  assert.strictEqual(buildKey(req, resp), 'GET /api/v1/items?page=1');
});
