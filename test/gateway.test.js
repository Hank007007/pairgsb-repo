'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { createApp } = require('../server/index');
const { createNullDriver } = require('../server/driver');
const { createCache } = require('../server/cache');

function startApp(options = {}) {
  const app = createApp(options);
  return new Promise((resolve) => {
    app.listen(0, '127.0.0.1', () => {
      const { port } = app.server.address();
      resolve({ app, baseUrl: `http://127.0.0.1:${port}` });
    });
  });
}

async function post(baseUrl, path, body, tenant = 'tenant-a') {
  const headers = { 'content-type': 'application/json' };
  if (tenant) {
    headers['x-session-tenant'] = tenant;
  }
  const res = await fetch(`${baseUrl}${path}`, {
    method: 'POST',
    headers,
    body: JSON.stringify(body),
  });
  const json = await res.json();
  return { status: res.status, json };
}

test('runs a single query through the gateway', async (t) => {
  const driver = createNullDriver();
  const { app, baseUrl } = await startApp({ driver });
  t.after(() => app.close());

  const { status, json } = await post(baseUrl, '/query', {
    query: { label: 'Person', props: { name: 'Alice' } },
  });

  assert.equal(status, 200);
  assert.equal(json.meta.tenant, 'tenant-a');
  assert.equal(driver.calls.length, 1);
  assert.match(driver.calls[0].cypher, /MATCH \(n:`Person`\)/);
});

test('runs a batch of two queries', async (t) => {
  const driver = createNullDriver();
  const { app, baseUrl } = await startApp({ driver });
  t.after(() => app.close());

  const { status, json } = await post(baseUrl, '/batch', {
    queries: [
      { label: 'Person', props: { name: 'Alice' } },
      { label: 'Company', props: { name: 'Acme' } },
    ],
  });

  assert.equal(status, 200);
  assert.equal(json.results.length, 2);
  assert.equal(driver.calls.length, 2);
});

test('serves a repeated query from the compiled-query cache', async (t) => {
  const driver = createNullDriver();
  const inner = createCache();
  let hits = 0;
  const cache = {
    get(key) {
      const value = inner.get(key);
      if (value) {
        hits += 1;
      }
      return value;
    },
    set(key, value) {
      return inner.set(key, value);
    },
    get size() {
      return inner.size;
    },
  };
  const { app, baseUrl } = await startApp({ driver, cache });
  t.after(() => app.close());

  const body = { query: { label: 'Person', props: { name: 'Alice' } } };

  const first = await post(baseUrl, '/query', body);
  const second = await post(baseUrl, '/query', body);

  assert.equal(first.status, 200);
  assert.equal(second.status, 200);
  assert.equal(driver.calls.length, 2);
  assert.equal(driver.calls[0].cypher, driver.calls[1].cypher);
  assert.equal(hits, 1);
  assert.equal(inner.size, 1);
});

test('rejects a request without a session', async (t) => {
  const { app, baseUrl } = await startApp({ driver: createNullDriver() });
  t.after(() => app.close());

  const { status } = await post(baseUrl, '/query', { query: { label: 'Person' } }, null);

  assert.equal(status, 401);
});
