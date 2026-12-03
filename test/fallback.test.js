import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, readFile, stat, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { SecretClient } from '../src/broker/client.js';
import { startBroker, staticRoutes } from './helpers/mock-broker.js';

test('writes the fallback mirror with owner-only permissions', async () => {
  const dir = await mkdtemp(path.join(tmpdir(), 'keycask-'));
  const fallbackPath = path.join(dir, 'fallback-secrets.json');
  const broker = await startBroker({
    handler: staticRoutes({
      'GET /v1/tenants/acme/secrets/api-token': {
        body: { secret: { name: 'api-token', value: 'tok-1', ttl: 60, version: 'v1' } },
      },
    }),
  });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 'initial-token',
    fallbackPath,
  });

  try {
    assert.equal(await client.get('api-token'), 'tok-1');
    const raw = await readFile(fallbackPath, 'utf8');
    const parsed = JSON.parse(raw);
    assert.equal(parsed.version, 1);
    assert.ok(Object.keys(parsed.entries).length > 0);

    if (process.platform !== 'win32') {
      const { mode } = await stat(fallbackPath);
      assert.equal(mode & 0o777, 0o600);
    }
  } finally {
    await broker.close();
    await rm(dir, { recursive: true, force: true });
  }
});
