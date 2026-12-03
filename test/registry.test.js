import test from 'node:test';
import assert from 'node:assert/strict';

import { createRegistry, TagRegistry, restoreCheckpoint } from '../src/index.js';
import { stamp } from './helpers.js';

test('a registry pre-populated by the engine resolves its tags', () => {
  const registry = createRegistry();

  assert.equal(registry.has('core.money'), true);
  assert.equal(registry.has('core.instant'), true);
  assert.equal(typeof registry.resolve('core.duration'), 'function');
});

test('third-party tags can be registered and resolved', () => {
  class Sku {
    constructor(payload) {
      this.v = payload;
    }
  }

  const registry = new TagRegistry();
  registry.register('acme.sku', Sku);

  assert.equal(registry.resolve('acme.sku'), Sku);
  assert.deepEqual(registry.names(), ['acme.sku']);
});

test('an unknown tag is reported during revive', () => {
  const registry = createRegistry();
  const root = { custom: { $t: 'acme.unknown', v: { a: 1 } } };
  const body = { formatVersion: 2, root };

  assert.throws(
    () => restoreCheckpoint(body, { registry }),
    (error) => error.name === 'CheckpointError' && /unknown tag/.test(error.message)
  );
});

test('registering a tag without a name or constructor is rejected', () => {
  const registry = new TagRegistry();

  assert.throws(() => registry.register('', class {}), TypeError);
  assert.throws(() => registry.register('acme.x', 42), TypeError);
});

test('a registered constructor receives the tag payload', () => {
  const registry = createRegistry();
  const root = { at: { $t: 'core.instant', v: 0 } };
  const body = { formatVersion: 2, root };

  const { value } = restoreCheckpoint(body, { registry });

  assert.ok(value.at instanceof Date);
  assert.equal(value.at.v, 0);
});
