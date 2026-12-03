import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createReplayStore } from '../src/dpop/replay.js';

function secondsFromNow(delta) {
  return Math.floor(Date.now() / 1000) + delta;
}

test('accepts an identifier the first time it is seen', async () => {
  const store = createReplayStore();
  const iat = secondsFromNow(0);

  assert.equal(await store.consume('jti-1', iat), true);
  assert.equal(store.size, 1);
});

test('rejects an identifier that was already recorded', async () => {
  const store = createReplayStore();
  const iat = secondsFromNow(0);

  assert.equal(await store.consume('jti-1', iat), true);
  assert.equal(await store.consume('jti-1', iat), false);
});

test('tracks identifiers independently', async () => {
  const store = createReplayStore();
  const iat = secondsFromNow(0);

  assert.equal(await store.consume('jti-1', iat), true);
  assert.equal(await store.consume('jti-2', iat), true);
  assert.equal(await store.consume('jti-1', iat), false);
  assert.equal(await store.consume('jti-2', iat), false);
});

test('drops entries once their retention has elapsed', async () => {
  const store = createReplayStore({ windowSec: 1 });
  const iat = secondsFromNow(-10);

  assert.equal(await store.consume('jti-old', iat), true);
  assert.equal(await store.consume('jti-new', secondsFromNow(0)), true);
  assert.equal(store.size, 1);
});
