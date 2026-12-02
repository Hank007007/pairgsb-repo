import test from 'node:test';
import assert from 'node:assert/strict';

import { validateContext, normalizeContext, CONTEXT_FIELDS } from '../src/seal/context.js';
import { InvalidContextError } from '../src/errors.js';

const good = { tenant: 'acme', purpose: 'billing', field: 'card_last4' };

test('CONTEXT_FIELDS names the three bound fields', () => {
  assert.deepEqual(CONTEXT_FIELDS, ['tenant', 'purpose', 'field']);
});

test('accepts a complete context', () => {
  assert.equal(validateContext(good), true);
});

test('accepts a context with extra metadata', () => {
  assert.equal(validateContext({ ...good, region: 'eu-west-1' }), true);
});

for (const field of CONTEXT_FIELDS) {
  test(`rejects a context missing ${field}`, () => {
    const partial = { ...good };
    delete partial[field];
    assert.throws(() => validateContext(partial), InvalidContextError);
  });
}

test('rejects an empty tenant', () => {
  assert.throws(() => validateContext({ ...good, tenant: '   ' }), InvalidContextError);
});

test('rejects a non-object context', () => {
  assert.throws(() => validateContext(null), InvalidContextError);
  assert.throws(() => validateContext('tenant=acme'), InvalidContextError);
});

test('normalizeContext copies the caller object', () => {
  const copy = normalizeContext(good);
  assert.notEqual(copy, good);
  assert.deepEqual(copy, good);
});
