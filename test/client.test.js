import { test } from 'node:test';
import assert from 'node:assert/strict';
import { SecretClient } from '../src/broker/client.js';
import { startBroker, staticRoutes } from './helpers/mock-broker.js';

const SECRET_PATH = '/v1/tenants/acme/secrets/db-password';

test('fetches a secret from the broker on a cold cache', async () => {
  const broker = await startBroker({
    handler: staticRoutes({
      [`GET ${SECRET_PATH}`]: {
        body: { secret: { name: 'db-password', value: 's3cr3t', ttl: 60, version: 'v1' } },
      },
    }),
  });
  const logs = [];
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 'initial-token',
    fallbackPath: null,
    logger: (line) => logs.push(line),
  });

  try {
    const value = await client.get('db-password');
    assert.equal(value, 's3cr3t');
    assert.equal(broker.requests.length, 1);
    assert.equal(broker.requests[0].method, 'GET');
    assert.equal(broker.requests[0].path, SECRET_PATH);

    const fetchLog = logs.find((line) => line.event === 'secret.fetch');
    assert.ok(fetchLog, 'expected a fetch audit log line');
    assert.ok(!JSON.stringify(fetchLog).includes('s3cr3t'), 'audit log leaked the secret');
  } finally {
    await broker.close();
  }
});

test('serves a second read from the in-process cache', async () => {
  const broker = await startBroker({
    handler: staticRoutes({
      [`GET ${SECRET_PATH}`]: {
        body: { secret: { name: 'db-password', value: 's3cr3t', ttl: 60, version: 'v1' } },
      },
    }),
  });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 'initial-token',
    fallbackPath: null,
  });

  try {
    assert.equal(await client.get('db-password'), 's3cr3t');
    assert.equal(await client.get('db-password'), 's3cr3t');
    assert.equal(broker.requests.length, 1);
  } finally {
    await broker.close();
  }
});

test('returns undefined from the cache when nothing has been stored', () => {
  const client = new SecretClient({
    baseUrl: 'http://127.0.0.1:1',
    tenant: 'acme',
    token: 'initial-token',
    fallbackPath: null,
  });
  assert.equal(client.cache.get('missing'), undefined);
});
