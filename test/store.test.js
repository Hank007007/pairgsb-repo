'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { Store } = require('../src/cache/store');

test('purge removes a single entry addressed by its complete key', () => {
  const store = new Store();
  const req = { method: 'GET', target: '/assets/app.css', headers: {} };
  store.put('GET /assets/app.css', req, { status: 200 }, [], 60);
  store.put('GET /assets/other.css', req, { status: 200 }, [], 60);

  const removed = store.purge('GET /assets/app.css');

  assert.strictEqual(removed, 1);
  assert.strictEqual(store.get('GET /assets/app.css'), null);
  assert.notStrictEqual(store.get('GET /assets/other.css'), null);
});
