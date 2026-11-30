'use strict';

const { describe, test } = require('node:test');
const assert = require('node:assert/strict');

const { parseRef } = require('../src/ref/parse');
const { mountMatch } = require('../src/access/authorize');
const { LeaseCache } = require('../src/cache/leases');
const { buildFields } = require('../src/log/fields');

describe('parseRef', () => {
  test('parses a normal reference', () => {
    const parsed = parseRef('vaultpin://acme/apps/billing/db-password');
    assert.equal(parsed.tenant, 'acme');
    assert.equal(parsed.mount, 'apps');
    assert.deepEqual(parsed.path, ['billing', 'db-password']);
    assert.equal(parsed.pathString, 'billing/db-password');
  });
});

describe('mountMatch', () => {
  test('returns true for an identical mount', () => {
    assert.equal(mountMatch('apps/billing', 'apps/billing'), true);
  });
});

describe('LeaseCache', () => {
  test('get returns what put stored', () => {
    const cache = new LeaseCache();
    cache.put(
      { tenant: 'acme', mount: 'apps/billing', pathString: 'db-password' },
      { value: { password: 'x' }, leaseId: 'lease-1', leaseDuration: 300 },
    );
    const hit = cache.get({
      tenant: 'acme',
      mount: 'apps/billing',
      pathString: 'db-password',
    });
    assert.ok(hit, 'entry should be present');
    assert.deepEqual(hit.value, { password: 'x' });
  });
});

describe('buildFields', () => {
  test('returns the standard fields for an object', () => {
    const parsed = {
      ref: 'vaultpin://acme/apps/billing/db-password',
      tenant: 'acme',
      mount: 'apps',
      pathString: 'billing/db-password',
    };
    const record = buildFields(parsed, { username: 'u' });
    assert.equal(record.event, 'secret.read');
    assert.equal(record.ref, parsed.ref);
    assert.equal(record.tenant, 'acme');
    assert.equal(record.mount, 'apps');
  });
});
