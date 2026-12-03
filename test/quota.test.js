import test from 'node:test';
import assert from 'node:assert/strict';

import { createRegistry, restoreCheckpoint } from '../src/index.js';
import { stamp } from './helpers.js';

test('a checkpoint within the configured quotas restores', () => {
  const registry = createRegistry();
  const config = { limits: { maxNodes: 100, maxDepth: 10, maxBytes: 8192 } };
  const root = { a: { b: { c: 1 } }, list: [1, 2, 3] };
  const body = stamp({ formatVersion: 2, root });

  const { report } = restoreCheckpoint(body, { registry, config });

  assert.deepEqual(report.limits, config.limits);
});

test('a checkpoint with several branches restores under generous limits', () => {
  const registry = createRegistry();
  const config = { limits: { maxNodes: 5000, maxDepth: 64, maxBytes: 65536 } };
  const root = {
    a: { b: [1, 2, 3], c: { d: true } },
    e: ['x', 'y'],
    f: null
  };
  const body = stamp({ formatVersion: 2, root });

  const { value } = restoreCheckpoint(body, { registry, config });

  assert.deepEqual(value.a.b, [1, 2, 3]);
  assert.equal(value.f, null);
});
