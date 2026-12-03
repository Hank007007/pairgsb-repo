import { test } from 'node:test';
import assert from 'node:assert/strict';
import { redact, REDACTED } from '../src/broker/redact.js';

test('redacts top-level credential fields', () => {
  const input = { username: 'svc', password: 'hunter2', token: 'abc' };
  assert.deepEqual(redact(input), {
    username: 'svc',
    password: REDACTED,
    token: REDACTED,
  });
});

test('leaves harmless top-level fields untouched', () => {
  const input = { host: 'db.internal', port: 5432, enabled: true };
  assert.deepEqual(redact(input), { host: 'db.internal', port: 5432, enabled: true });
});

test('returns primitives unchanged', () => {
  assert.equal(redact('plain'), 'plain');
  assert.equal(redact(42), 42);
  assert.equal(redact(null), null);
  assert.equal(redact(undefined), undefined);
});

test('does not mutate the input object', () => {
  const input = { user: 'svc', password: 'hunter2' };
  const out = redact(input);
  assert.equal(input.password, 'hunter2');
  assert.notEqual(out, input);
});
