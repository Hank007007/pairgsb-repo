import test from 'node:test';
import assert from 'node:assert/strict';

import { createRegistry, Money, CURRENT_FORMAT_VERSION, restoreCheckpoint } from '../src/index.js';
import { stamp } from './helpers.js';

test('the current format version is stable', () => {
  assert.equal(CURRENT_FORMAT_VERSION, 2);
});

test('a v1 body without a format version migrates to v2', () => {
  const registry = createRegistry();
  const variables = {
    orderId: 'ord-7',
    total: { $t: 'core.money', amount: 3500, currency: 'CNY' }
  };
  const body = { variables };

  const { value, report } = restoreCheckpoint(body, { registry });

  assert.equal(report.migrated, true);
  assert.equal(report.formatVersion, 2);
  assert.equal(value.orderId, 'ord-7');
  assert.ok(value.total instanceof Money);
  assert.deepEqual(value.total.v, { amount: 3500, currency: 'CNY' });
});

test('a migrated body is not written back to the source text', () => {
  const registry = createRegistry();
  const text = JSON.stringify({
    variables: { a: { $t: 'core.money', amount: 1, currency: 'CNY' } }
  });

  restoreCheckpoint(text, { registry });

  assert.deepEqual(JSON.parse(text), {
    variables: { a: { $t: 'core.money', amount: 1, currency: 'CNY' } }
  });
});

test('an explicit v1 formatVersion migrates the same way', () => {
  const registry = createRegistry();
  const body = { formatVersion: 1, root: { tag: { $t: 'core.money', amount: 5, currency: 'JPY' } } };

  const { value, report } = restoreCheckpoint(body, { registry });

  assert.equal(report.migrated, true);
  assert.ok(value.tag instanceof Money);
});
