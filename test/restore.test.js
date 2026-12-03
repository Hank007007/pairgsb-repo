import test from 'node:test';
import assert from 'node:assert/strict';

import { createRegistry, Money, restoreCheckpoint } from '../src/index.js';
import { stamp } from './helpers.js';

test('current-version checkpoint round trips to the same values', () => {
  const registry = createRegistry();
  const root = {
    orderId: 'ord-1',
    total: { $t: 'core.money', v: { amount: 1200, currency: 'CNY' } },
    steps: ['reserve', 'charge'],
    note: null
  };
  const body = stamp({ formatVersion: 2, root });

  const { value, report } = restoreCheckpoint(body, { registry });

  assert.equal(value.orderId, 'ord-1');
  assert.ok(value.total instanceof Money);
  assert.deepEqual(value.total.v, { amount: 1200, currency: 'CNY' });
  assert.deepEqual(value.steps, ['reserve', 'charge']);
  assert.equal(value.note, null);
  assert.equal(report.formatVersion, 2);
  assert.equal(report.migrated, false);
  assert.equal(report.digest.stored, report.digest.computed);
});

test('plain object trees are revived unchanged', () => {
  const registry = createRegistry();
  const root = { a: { b: { c: 3 } }, flag: true };
  const body = stamp({ formatVersion: 2, root });

  const { value } = restoreCheckpoint(body, { registry });

  assert.deepEqual(value, root);
});

test('a shallow tree keeps its shape', () => {
  const registry = createRegistry();
  const root = { user: 'ada', counter: 7 };
  const body = stamp({ formatVersion: 2, root });

  const { value } = restoreCheckpoint({ formatVersion: 2, root: body.root }, { registry });

  assert.equal(value.user, 'ada');
  assert.equal(value.counter, 7);
});

test('a tagged value nested in an array is revived', () => {
  const registry = createRegistry();
  const root = {
    lines: [
      { sku: 'a', price: { $t: 'core.money', v: { amount: 100, currency: 'USD' } } },
      { sku: 'b', price: { $t: 'core.money', v: { amount: 250, currency: 'USD' } } }
    ]
  };
  const body = stamp({ formatVersion: 2, root });

  const { value } = restoreCheckpoint(body, { registry });

  assert.equal(value.lines.length, 2);
  assert.ok(value.lines[0].price instanceof Money);
  assert.ok(value.lines[1].price instanceof Money);
  assert.equal(value.lines[1].price.v.amount, 250);
});

test('a deeper tree with tagged and untagged branches restores', () => {
  const registry = createRegistry();
  const root = {
    workflow: {
      id: 'wf-9',
      stages: [
        {
          name: 'settle',
          context: {
            budget: { $t: 'core.money', v: { amount: 900, currency: 'EUR' } },
            attempt: { count: 2, last: { ok: true, nested: { depth: 3 } } }
          }
        }
      ]
    }
  };
  const body = { formatVersion: 2, root };

  const { value } = restoreCheckpoint(body, { registry });

  assert.deepEqual(value.workflow.stages[0].context.attempt, {
    count: 2,
    last: { ok: true, nested: { depth: 3 } }
  });
  assert.ok(value.workflow.stages[0].context.budget instanceof Money);
  assert.equal(value.workflow.stages[0].context.budget.v.amount, 900);
});

test('a checkpoint without a digest is accepted', () => {
  const registry = createRegistry();
  const body = { formatVersion: 2, root: { ok: true } };

  const { value, report } = restoreCheckpoint(body, { registry });

  assert.deepEqual(value, { ok: true });
  assert.equal(report.digest.stored, null);
  assert.equal(report.digest.ok, false);
});

test('restoring from JSON text matches restoring a parsed body', () => {
  const registry = createRegistry();
  const root = { id: 'x', tags: ['p', 'q'] };
  const text = JSON.stringify(stamp({ formatVersion: 2, root }));

  const fromText = restoreCheckpoint(text, { registry });
  const fromValue = restoreCheckpoint(JSON.parse(text), { registry });

  assert.deepEqual(fromText.value, fromValue.value);
  assert.equal(fromText.report.digest.computed, fromValue.report.digest.computed);
});
