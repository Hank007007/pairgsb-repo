import test from 'node:test';
import assert from 'node:assert/strict';

import { nextNonce, nonceLength } from '../src/seal/nonce.js';

test('nonces are 96 bits', () => {
  assert.equal(nonceLength(), 12);
  assert.equal(nextNonce().length, 12);
});

test('successive nonces differ', () => {
  const first = nextNonce();
  const second = nextNonce();
  assert.notDeepEqual(first, second);
});

test('nonces within one DEK lifetime do not repeat in a short burst', () => {
  const seen = new Set();
  for (let i = 0; i < 100; i += 1) {
    seen.add(nextNonce().toString('hex'));
  }
  assert.equal(seen.size, 100);
});
