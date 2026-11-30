'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { handle } = require('../src/edge/proxy');
const { Store } = require('../src/cache/store');

test('a 200 response without Vary is served from cache on the second request', async () => {
  const store = new Store();
  let calls = 0;
  const origin = async () => {
    calls += 1;
    return {
      status: 200,
      headers: [
        'Date: Mon, 01 Dec 2025 10:00:00 GMT',
        'Cache-Control: public, max-age=60',
        'Content-Type: application/json',
      ],
      body: '{"ok":true}',
    };
  };
  const req = { method: 'GET', target: '/api/v1/health', headers: {} };

  const first = await handle(req, origin, store);
  const second = await handle(req, origin, store);

  assert.strictEqual(calls, 1);
  assert.strictEqual(first.hit, false);
  assert.strictEqual(second.hit, true);
  assert.strictEqual(second.body, '{"ok":true}');
  assert.strictEqual(store.size(), 1);
});
