import test from 'node:test';
import assert from 'node:assert/strict';

import { matchHost } from '../lib/host.js';

test('matches an exact host', () => {
  assert.equal(matchHost('example.com', 'example.com'), true);
});

test('does not match a different host', () => {
  assert.equal(matchHost('example.com', 'other.test'), false);
});

test('does not match an empty host', () => {
  assert.equal(matchHost('example.com', ''), false);
});
