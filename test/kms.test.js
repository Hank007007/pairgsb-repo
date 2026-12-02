import test from 'node:test';
import assert from 'node:assert/strict';

import { createDekfence } from '../src/index.js';
import { KeyService } from '../src/kms/kms.js';
import { LocalKeyStore } from '../src/kms/key-store.js';
import { IntegrityError, KeyNotFoundError } from '../src/errors.js';

const ctx = { tenant: 'acme', purpose: 'billing', field: 'card_last4' };

test('a wrapped DEK unwraps to the original material', () => {
  const store = new LocalKeyStore();
  store.createKek('kek-main');
  const kms = new KeyService(store);
  const generated = kms.generateDataKey('kek-main');
  const unwrapped = kms.unwrap('kek-main', generated.keyVersion, generated.wrappedDek);
  assert.deepEqual(unwrapped, generated.dek);
});

test('wrapped DEKs differ between calls', () => {
  const store = new LocalKeyStore();
  store.createKek('kek-main');
  const kms = new KeyService(store);
  const a = kms.generateDataKey('kek-main');
  const b = kms.generateDataKey('kek-main');
  assert.notEqual(a.wrappedDek, b.wrappedDek);
  assert.notDeepEqual(a.dek, b.dek);
});

test('unwrap rejects a wrapped DEK from another KEK', () => {
  const store = new LocalKeyStore();
  store.createKek('kek-main');
  store.createKek('kek-other');
  const kms = new KeyService(store);
  const generated = kms.generateDataKey('kek-main');
  assert.throws(() => kms.unwrap('kek-other', 1, generated.wrappedDek), IntegrityError);
});

test('rotateKek advances the active version', async () => {
  const app = createDekfence();
  app.createKek('kek-main');

  const report = await app.rotateKek('kek-main');
  assert.equal(report.fromVersion, 1);
  assert.equal(report.toVersion, 2);
  assert.equal(app.kms.store.activeVersion('kek-main'), 2);

  const envelope = await app.seal({ kekId: 'kek-main', context: ctx, plaintext: 'after' });
  const opened = await app.open({ context: ctx, envelope });
  assert.equal(opened.plaintext.toString('utf8'), 'after');
  assert.equal(opened.keyVersion, 2);
});

test('rotateKek can target an explicit version', async () => {
  const app = createDekfence();
  app.createKek('kek-main');
  const report = await app.rotateKek('kek-main', { keyVersion: 7 });
  assert.equal(report.toVersion, 7);
  assert.deepEqual(app.kms.store.versions('kek-main'), [7]);
});

test('rotateKek rejects an unknown KEK', async () => {
  const app = createDekfence();
  await assert.rejects(() => app.rotateKek('missing'), KeyNotFoundError);
});
