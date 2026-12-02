import test from 'node:test';
import assert from 'node:assert/strict';

import { createDekfence } from '../src/index.js';

const ctx = { tenant: 'acme', purpose: 'billing', field: 'card_last4' };

async function build() {
  const app = createDekfence();
  app.createKek('kek-main');
  return app;
}

test('healthz responds ok', async () => {
  const app = await build();
  const res = await app.http({ method: 'GET', url: '/healthz', body: '' });
  assert.equal(res.status, 200);
  assert.deepEqual(res.body, { ok: true });
});

test('seal then open over the HTTP surface', async () => {
  const app = await build();
  const sealed = await app.http({
    method: 'POST',
    url: '/v1/seal',
    body: JSON.stringify({ kekId: 'kek-main', context: ctx, plaintext: 'hello http' })
  });
  assert.equal(sealed.status, 200);

  const opened = await app.http({
    method: 'POST',
    url: '/v1/open',
    body: JSON.stringify({ context: ctx, envelope: sealed.body.envelope })
  });
  assert.equal(opened.status, 200);
  assert.equal(opened.body.plaintext, 'hello http');
  assert.equal(opened.body.keyVersion, 1);
});

test('unknown route is a 404', async () => {
  const app = await build();
  const res = await app.http({ method: 'GET', url: '/nope', body: '' });
  assert.equal(res.status, 404);
});

test('sealing with an unknown KEK maps to 409', async () => {
  const app = await build();
  const res = await app.http({
    method: 'POST',
    url: '/v1/seal',
    body: JSON.stringify({ kekId: 'nope', context: ctx, plaintext: 'x' })
  });
  assert.equal(res.status, 409);
  assert.equal(res.body.error, 'KEY_NOT_FOUND');
});

test('rotating over HTTP reports the version change', async () => {
  const app = await build();
  const res = await app.http({
    method: 'POST',
    url: '/v1/rotate',
    body: JSON.stringify({ kekId: 'kek-main' })
  });
  assert.equal(res.status, 200);
  assert.equal(res.body.fromVersion, 1);
  assert.equal(res.body.toVersion, 2);
});
