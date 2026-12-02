import test from 'node:test';
import assert from 'node:assert/strict';

import { createDekfence } from '../src/index.js';
import { IntegrityError, KeyNotFoundError } from '../src/errors.js';

function build() {
  const app = createDekfence();
  app.createKek('kek-main');
  return app;
}

const billing = { tenant: 'acme', purpose: 'billing', field: 'card_last4' };

test('seals and opens a string field', async () => {
  const app = build();
  const envelope = await app.seal({ kekId: 'kek-main', context: billing, plaintext: '4242' });
  assert.equal(typeof envelope, 'string');

  const opened = await app.open({ context: billing, envelope });
  assert.equal(opened.plaintext.toString('utf8'), '4242');
  assert.equal(opened.kekId, 'kek-main');
  assert.equal(opened.keyVersion, 1);
});

test('seals and opens a binary payload', async () => {
  const app = build();
  const payload = Buffer.from([0, 1, 2, 3, 250, 251, 252]);
  const envelope = await app.seal({ kekId: 'kek-main', context: billing, plaintext: payload });
  const opened = await app.open({ context: billing, envelope });
  assert.deepEqual(opened.plaintext, payload);
});

test('distinct fields produce distinct ciphertexts', async () => {
  const app = build();
  const a = await app.seal({ kekId: 'kek-main', context: billing, plaintext: 'value' });
  const b = await app.seal({
    kekId: 'kek-main',
    context: { ...billing, field: 'card_expiry' },
    plaintext: 'value'
  });
  assert.notEqual(a, b);

  const opened = await app.open({
    context: { ...billing, field: 'card_expiry' },
    envelope: b
  });
  assert.equal(opened.plaintext.toString('utf8'), 'value');
});

test('rejects an empty plaintext', async () => {
  const app = build();
  await assert.rejects(
    () => app.seal({ kekId: 'kek-main', context: billing, plaintext: '' }),
    TypeError
  );
});

test('rejects an unknown KEK when sealing', async () => {
  const app = build();
  await assert.rejects(
    () => app.seal({ kekId: 'nope', context: billing, plaintext: 'x' }),
    KeyNotFoundError
  );
});

test('rejects a tampered ciphertext body', async () => {
  const app = build();
  const envelope = await app.seal({ kekId: 'kek-main', context: billing, plaintext: 'secret' });
  const decoded = JSON.parse(Buffer.from(envelope, 'base64url').toString('utf8'));
  const body = Buffer.from(decoded.ciphertext, 'base64url');
  body[0] ^= 0xff;
  decoded.ciphertext = body.toString('base64url');
  const forged = Buffer.from(JSON.stringify(decoded), 'utf8').toString('base64url');

  await assert.rejects(() => app.open({ context: billing, envelope: forged }), IntegrityError);
});

test('sealAndStore / openStored persists an envelope by id', async () => {
  const app = build();
  const stored = await app.sealAndStore({
    kekId: 'kek-main',
    context: billing,
    plaintext: 'persisted',
    label: 'row-1'
  });
  assert.equal(stored.id, 'row-1');
  assert.equal(app.store.size(), 1);

  const opened = await app.openStored('row-1', { context: billing });
  assert.equal(opened.plaintext.toString('utf8'), 'persisted');
});
