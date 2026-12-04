// Self-verification for the four pre-review findings against
// docs/secret-broker.md. Run with: node scripts/verify-fixes.mjs
// This script is intentionally outside test/ so `node --test` is unaffected.

import assert from 'node:assert/strict';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';

import { redact, REDACTED } from '../src/broker/redact.js';
import { SecretCache, cacheKey } from '../src/broker/cache.js';
import { SecretClient } from '../src/broker/client.js';
import { AuthenticationError, HttpTransport } from '../src/transport/http.js';
import { startBroker } from '../test/helpers/mock-broker.js';

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

let passed = 0;
const failures = [];

async function scenario(name, fn) {
  try {
    await fn();
    passed += 1;
    console.log(`PASS  ${name}`);
  } catch (error) {
    failures.push({ name, error });
    const detail = error && error.stack ? error.stack.split('\n').slice(0, 4).join('\n      ') : String(error);
    console.log(`FAIL  ${name}\n      ${detail}`);
  }
}

await scenario('1a redact recursively masks nested objects/arrays and compound names', () => {
  const input = {
    password: 'pw-first',
    Password: 'pw-upper',
    PASSWORD: 'pw-shout',
    username: 'svc',
    meta: { apiKey: 'sk-live-123', ApiKey: 'sk-cap-456', note: 'keep-me' },
    labels: [{ clientSecret: 'shh-secret', label: 'prod' }, { name: 'second-label' }],
    headers: {
      Authorization: 'Bearer old-token',
      'X-Auth-Token': 'xtok-789',
      'X-Api-Key': 'xapi-000',
    },
    deep: { list: [{ privateKey: 'priv-key-value' }] },
    credentials: { user: 'u', pass: 'p' },
    count: 42,
    active: true,
  };

  const output = redact(input);
  const dumped = JSON.stringify(output);
  for (const leaked of [
    'pw-first',
    'pw-upper',
    'pw-shout',
    'sk-live-123',
    'sk-cap-456',
    'shh-secret',
    'Bearer old-token',
    'xtok-789',
    'xapi-000',
    'priv-key-value',
  ]) {
    assert.ok(!dumped.includes(leaked), `plaintext value leaked in redacted output: ${leaked}`);
  }

  assert.equal(output.password, REDACTED);
  assert.equal(output.Password, REDACTED);
  assert.equal(output.PASSWORD, REDACTED);
  assert.equal(output.meta.apiKey, REDACTED);
  assert.equal(output.meta.ApiKey, REDACTED);
  assert.equal(output.meta.note, 'keep-me');
  assert.equal(output.labels[0].clientSecret, REDACTED);
  assert.equal(output.labels[0].label, 'prod');
  assert.equal(output.labels[1].name, 'second-label');
  assert.equal(output.labels.length, 2);
  assert.equal(output.headers.Authorization, REDACTED);
  assert.equal(output.headers['X-Auth-Token'], REDACTED);
  assert.equal(output.headers['X-Api-Key'], REDACTED);
  assert.equal(output.deep.list[0].privateKey, REDACTED);
  assert.equal(output.credentials, REDACTED);
  assert.equal(output.username, 'svc');
  assert.equal(output.count, 42);
  assert.equal(output.active, true);

  assert.equal(redact([{ token: 't' }, 'ok'])[0].token, REDACTED);
  assert.deepEqual(redact('plain'), 'plain');
  assert.deepEqual(redact(null), null);

  assert.equal(input.meta.apiKey, 'sk-live-123');
  assert.equal(input.labels[0].clientSecret, 'shh-secret');
  assert.notEqual(output, input);
});

await scenario('1b client audit logger stays free of nested plaintext secrets', async () => {
  const broker = await startBroker({
    handler: () => ({
      status: 200,
      body: { secret: { value: 'x', meta: { apiKey: 'sk-live-123' }, labels: [{ clientSecret: 'shh' }] } },
    }),
  });
  const logs = [];
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 't0',
    fallbackPath: null,
    logger: (line) => logs.push(line),
  });
  try {
    const value = await client.get('nested-secret');
    assert.equal(value, 'x');
    console.log(`      logger lines: ${logs.map((line) => JSON.stringify(line)).join(' | ')}`);
    const blob = JSON.stringify(logs);
    for (const leaked of ['sk-live-123', 'shh', 'sk-live']) {
      assert.ok(!blob.includes(leaked), `audit logger leaked plaintext: ${leaked}`);
    }
  } finally {
    await broker.close();
  }
});

await scenario('2a cache.get uses the entry own ttl, global ttl only as fallback', async () => {
  const cache = new SecretCache({ ttl: 300, fallbackPath: null });
  const t0 = 1_700_000_000_000;

  await cache.set('short-ttl', { value: 'short-value', ttl: 10, version: 'v1' }, t0);
  assert.equal(cache.get('short-ttl', t0 + 9_999), 'short-value');
  assert.equal(cache.get('short-ttl', t0 + 10_000), undefined);
  assert.equal(cache.get('short-ttl', t0 + 11_000), undefined);

  await cache.set('global-ttl', { value: 'global-value', version: 'v1' }, t0);
  assert.equal(cache.get('global-ttl', t0 + 299_000), 'global-value');
  assert.equal(cache.get('global-ttl', t0 + 300_000), undefined);

  const shortGlobal = new SecretCache({ ttl: 5, fallbackPath: null });
  await shortGlobal.set('k', { value: 'v' }, t0);
  assert.equal(shortGlobal.get('k', t0 + 4_999), 'v');
  assert.equal(shortGlobal.get('k', t0 + 5_000), undefined);
});

await scenario('2b readFallback applies the same per-entry ttl rule', async () => {
  const dir = await mkdtemp(path.join(tmpdir(), 'keycask-verify-'));
  try {
    const fallbackPath = path.join(dir, 'fallback-secrets.json');
    const t0 = 1_700_000_000_000;

    const writer = new SecretCache({ ttl: 300, fallbackPath });
    await writer.set('fb-short', { value: 'fb-short-value', ttl: 10, version: 'v1' }, t0);
    await writer.set('fb-default', { value: 'fb-default-value', version: 'v1' }, t0);

    const reader = new SecretCache({ ttl: 300, fallbackPath });
    assert.equal(await reader.readFallback('fb-short', t0 + 9_000), 'fb-short-value');
    assert.equal(await reader.readFallback('fb-short', t0 + 11_000), undefined);
    assert.equal(await reader.readFallback('fb-default', t0 + 299_000), 'fb-default-value');
    assert.equal(await reader.readFallback('fb-default', t0 + 301_000), undefined);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});

await scenario('2c client re-fetches after the broker-provided short ttl expires', async () => {
  let hits = 0;
  const broker = await startBroker({
    handler: () => {
      hits += 1;
      return { body: { secret: { name: 'fast', value: `value-v${hits}`, ttl: 1, version: `v${hits}` } } };
    },
  });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 't',
    ttl: 300,
    fallbackPath: null,
    logger: () => {},
  });
  try {
    assert.equal(await client.get('fast'), 'value-v1');
    assert.equal(await client.get('fast'), 'value-v1');
    assert.equal(hits, 1);
    await sleep(1150);
    assert.equal(await client.get('fast'), 'value-v2');
    assert.equal(hits, 2);
  } finally {
    await broker.close();
  }
});

await scenario('3 rotate writes the canonical cache key so the next get sees v2', async () => {
  let version = 'v1';
  const broker = await startBroker({
    handler: () => ({
      body: {
        secret: {
          name: 'db-password',
          value: version === 'v1' ? 'old-password' : 'new-password',
          ttl: 300,
          version,
        },
      },
    }),
  });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 't0',
    fallbackPath: null,
    logger: () => {},
  });
  try {
    assert.equal(await client.get('db-password'), 'old-password');
    version = 'v2';
    assert.equal(await client.rotate('db-password'), 'new-password');
    assert.equal(await client.get('db-password'), 'new-password');
    assert.equal(broker.requests.length, 2);

    const entry = client.cache.entries.get(cacheKey('acme', 'db-password'));
    assert.ok(entry, 'canonical cache entry missing');
    assert.equal(entry.version, 'v2');
    assert.equal(entry.value, 'new-password');
    assert.ok(
      !client.cache.entries.has('acme:db-password'),
      'rotate must share the cacheKey() key space with get()',
    );
  } finally {
    await broker.close();
  }
});

await scenario('3b rotate/get agree on names containing slash and colon', async () => {
  let version = 'v1';
  const name = 'db/password:prod';
  const broker = await startBroker({
    handler: (req) => {
      assert.ok(req.url.includes(encodeURIComponent(name)), `name not encoded in path: ${req.url}`);
      return {
        body: { secret: { name, value: version === 'v1' ? 'old-scoped' : 'new-scoped', ttl: 300, version } },
      };
    },
  });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 't0',
    fallbackPath: null,
    logger: () => {},
  });
  try {
    assert.equal(await client.get(name), 'old-scoped');
    version = 'v2';
    assert.equal(await client.rotate(name), 'new-scoped');
    assert.equal(await client.get(name), 'new-scoped');
  } finally {
    await broker.close();
  }
});

await scenario('4a 401 replay rebuilds authorization and signature with the new token', async () => {
  const broker = await startBroker({
    handler: (req) => {
      if (req.headers.authorization === 'Bearer new-token') {
        return { status: 200, body: { secret: { value: 'fresh-secret', ttl: 60, version: 'v2' } } };
      }
      return { status: 401, body: { error: 'unauthorized' } };
    },
  });
  let refreshes = 0;
  const logs = [];
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 'old-token',
    refreshToken: async () => {
      refreshes += 1;
      return 'new-token';
    },
    fallbackPath: null,
    logger: (line) => logs.push(line),
  });
  try {
    const value = await client.get('db-password');
    assert.equal(value, 'fresh-secret');
    assert.equal(refreshes, 1);
    assert.equal(broker.requests.length, 2);
    assert.equal(broker.requests[0].headers.authorization, 'Bearer old-token');
    assert.equal(broker.requests[1].headers.authorization, 'Bearer new-token');
    assert.notEqual(
      broker.requests[0].headers['x-keycask-signature'],
      broker.requests[1].headers['x-keycask-signature'],
      'retry must recompute the signature from the new token',
    );
    assert.notEqual(broker.requests[0].headers['x-keycask-token'], broker.requests[1].headers['x-keycask-token']);
    assert.ok(logs.some((line) => line.event === 'auth.retry'), 'expected an auth.retry audit line');
    assert.equal(client.token, 'new-token');
  } finally {
    await broker.close();
  }
});

await scenario('4b persistent 401 after refresh raises AuthenticationError after one replay', async () => {
  const broker = await startBroker({ handler: () => ({ status: 401, body: { error: 'no' } }) });
  const client = new SecretClient({
    baseUrl: broker.url,
    tenant: 'acme',
    token: 'old-token',
    refreshToken: async () => 'new-token',
    fallbackPath: null,
    logger: () => {},
  });
  try {
    await assert.rejects(() => client.get('db-password'), (error) => error instanceof AuthenticationError);
    assert.equal(broker.requests.length, 2, 'exactly one replay is allowed');
    assert.equal(broker.requests[1].headers.authorization, 'Bearer new-token');
  } finally {
    await broker.close();
  }
});

await scenario('4c transport without a refresh hook raises AuthenticationError without replay', async () => {
  const broker = await startBroker({ handler: () => ({ status: 401 }) });
  const transport = new HttpTransport({
    baseUrl: broker.url,
    tokenProvider: () => 'old-token',
    logger: () => {},
  });
  try {
    await assert.rejects(() => transport.request({ method: 'GET', path: '/v1/tenants/acme/secrets/x' }), AuthenticationError);
    assert.equal(broker.requests.length, 1);
  } finally {
    await broker.close();
  }
});

console.log(`\n${passed} scenario(s) passed, ${failures.length} failed`);
if (failures.length > 0) {
  process.exitCode = 1;
} else {
  console.log('ALL VERIFICATION CHECKS PASSED');
}
