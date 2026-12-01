'use strict';

const test = require('node:test');
const assert = require('node:assert');
const { handle } = require('../src/edge/proxy');
const { Store } = require('../src/cache/store');
const { parseLines, normalizeValue, getHeader } = require('../src/http/headers');
const { buildKey } = require('../src/cache/key');
const { parseResponse } = require('../src/http/response');
const { isStorable } = require('../src/cache/policy');

function clock() {
  let t = 0;
  return { now: () => t, advance: (ms) => { t += ms; } };
}

function storeOf() {
  const c = clock();
  return { clock: c, store: new Store({ now: c.now }) };
}

const JSON_HEADERS = ['Content-Type: application/json'];

test('Vary X-Tenant gives two tenants separate entries (INC-1041)', async () => {
  const { store } = storeOf();
  const origin = async (req) => ({
    status: 200,
    headers: ['Cache-Control: public, max-age=60', 'Vary: X-Tenant'].concat(JSON_HEADERS),
    body: 'tenant=' + getHeader(req.headers, 'x-tenant'),
  });
  const target = '/api/v1/invoices';
  const a = { method: 'GET', target, headers: { 'X-Tenant': 'tenant-a' } };
  const b = { method: 'GET', target, headers: { 'X-Tenant': 'tenant-b' } };

  const a1 = await handle(a, origin, store);
  const b1 = await handle(b, origin, store);
  const a2 = await handle(a, origin, store);
  const b2 = await handle(b, origin, store);

  assert.strictEqual(store.size(), 2);
  assert.notStrictEqual(a1.key, b1.key);
  assert.strictEqual(a2.hit, true);
  assert.strictEqual(b2.hit, true);
  assert.strictEqual(a2.body, 'tenant=tenant-a');
  assert.strictEqual(b2.body, 'tenant=tenant-b');
});

test('query strings participate verbatim: duplicates and order are distinct keys', () => {
  const resp = parseResponse({ status: 200, headers: ['Cache-Control: max-age=60'], body: '' });
  const k1 = buildKey({ method: 'GET', target: '/x?a=1&a=2', headers: {} }, resp);
  const k2 = buildKey({ method: 'GET', target: '/x?a=2', headers: {} }, resp);
  const k3 = buildKey({ method: 'GET', target: '/x?b=2&a=1', headers: {} }, resp);
  const k4 = buildKey({ method: 'GET', target: '/x?a=1&b=2', headers: {} }, resp);
  assert.strictEqual(k1, 'GET /x?a=1&a=2');
  assert.notStrictEqual(k1, k2);
  assert.notStrictEqual(k3, k4);
});

test('GET and HEAD are different keys', () => {
  const resp = parseResponse({ status: 200, headers: ['Cache-Control: max-age=60'], body: '' });
  const get = buildKey({ method: 'get', target: '/r', headers: {} }, resp);
  const head = buildKey({ method: 'HEAD', target: '/r', headers: {} }, resp);
  assert.strictEqual(get, 'GET /r');
  assert.notStrictEqual(get, head);
});

test('headers: lower-cased names, repeated values joined, OWS trimmed only at the ends', () => {
  const parsed = parseLines(['Accept: gzip', 'accept: br', 'X-Mid:\tone  two\t', 'X-Empty:']);
  assert.strictEqual(parsed.accept, 'gzip, br');
  assert.strictEqual(parsed['x-mid'], 'one  two');
  assert.strictEqual(parsed['x-empty'], '');
  assert.strictEqual(normalizeValue('\t gzip \t'), 'gzip');
  assert.strictEqual(normalizeValue('a  b'), 'a  b');
  assert.strictEqual(normalizeValue('a b'), 'a b');
  assert.notStrictEqual(normalizeValue('a  b'), normalizeValue('a b'));
});

test('repeated varied header values join in arrival order; absent differs from empty', () => {
  const resp = parseResponse({
    status: 200,
    headers: ['Cache-Control: max-age=60', 'Vary: X-Tag'],
    body: '',
  });
  const joined = buildKey(
    { method: 'GET', target: '/r', headers: parseLines(['X-Tag: one', 'X-Tag: two']) },
    resp
  );
  assert.strictEqual(joined, 'GET /r x-tag:one, two');
  const absent = buildKey({ method: 'GET', target: '/r', headers: {} }, resp);
  const empty = buildKey({ method: 'GET', target: '/r', headers: { 'x-tag': '' } }, resp);
  assert.notStrictEqual(absent, empty);
  assert.strictEqual(absent, 'GET /r x-tag');
  assert.strictEqual(empty, 'GET /r x-tag:');
});

test('Vary name matching is case-insensitive and names sort before keying', () => {
  const resp = parseResponse({
    status: 200,
    headers: ['Cache-Control: max-age=60', 'Vary: Z-Last, a-first'],
    body: '',
  });
  const key = buildKey(
    { method: 'GET', target: '/r', headers: { 'A-FIRST': '1', 'z-last': '2' } },
    resp
  );
  assert.strictEqual(key, 'GET /r a-first:1;z-last:2');
});

test('Vary * and unretained Vary names are uncacheable', () => {
  for (const vary of ['*', 'Authorization', 'cookie', 'X-Forwarded-For', 'X-Request-Id']) {
    const resp = parseResponse({
      status: 200,
      headers: ['Cache-Control: max-age=60', 'Vary: ' + vary],
      body: '',
    });
    assert.strictEqual(buildKey({ method: 'GET', target: '/r', headers: {} }, resp), null, vary);
    assert.strictEqual(isStorable(resp, { method: 'GET', headers: {} }), false, vary);
  }
});

test('forbidden responses never enter the shared cache', async () => {
  const { store } = storeOf();
  const cases = [
    ['no-store', ['Cache-Control: no-store, max-age=60']],
    ['private', ['Cache-Control: private, max-age=60']],
    ['set-cookie', ['Cache-Control: public, max-age=60', 'Set-Cookie: sid=abc; HttpOnly']],
  ];
  for (const [name, headers] of cases) {
    let calls = 0;
    const origin = async () => {
      calls += 1;
      return { status: 200, headers, body: 'x' };
    };
    const req = { method: 'GET', target: '/' + name, headers: {} };
    const first = await handle(req, origin, store);
    const second = await handle(req, origin, store);
    assert.strictEqual(first.hit, false, name);
    assert.strictEqual(second.hit, false, name);
    assert.strictEqual(calls, 2, name);
  }
  assert.strictEqual(store.size(), 0);
});

test('only GET and HEAD responses are storable', () => {
  const resp = parseResponse({
    status: 200,
    headers: ['Cache-Control: public, max-age=60'],
    body: '',
  });
  for (const method of ['POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS']) {
    assert.strictEqual(isStorable(resp, { method, headers: {} }), false, method);
  }
  assert.strictEqual(isStorable(resp, { method: 'GET', headers: {} }), true);
  assert.strictEqual(isStorable(resp, { method: 'HEAD', headers: {} }), true);
});

test('credentialed requests need public and s-maxage; entries never cross credentials', async () => {
  const { store } = storeOf();
  let allowed = false;
  const origin = async (req) => {
    const authed = getHeader(req.headers, 'authorization') !== undefined;
    const cc = allowed ? 'Cache-Control: public, s-maxage=60' : 'Cache-Control: max-age=60';
    return { status: 200, headers: [cc].concat(JSON_HEADERS), body: authed ? 'secret' : 'anon' };
  };
  const target = '/api/v1/me';
  const authed = { method: 'GET', target, headers: { Authorization: 'Bearer t' } };
  const anon = { method: 'GET', target, headers: {} };

  const a1 = await handle(authed, origin, store);
  const a2 = await handle(authed, origin, store);
  assert.strictEqual(a1.hit, false);
  assert.strictEqual(a2.hit, false);
  assert.strictEqual(a2.body, 'secret');
  const n1 = await handle(anon, origin, store);
  const n2 = await handle(anon, origin, store);
  assert.strictEqual(n1.hit, false);
  assert.strictEqual(n2.hit, true);
  assert.strictEqual(n2.body, 'anon');
  const a3 = await handle(authed, origin, store);
  assert.strictEqual(a3.body, 'secret');
  assert.strictEqual(store.size(), 1);

  allowed = true;
  const a4 = await handle(authed, origin, store);
  const a5 = await handle(authed, origin, store);
  assert.strictEqual(a4.hit, false);
  assert.strictEqual(a5.hit, true);
  assert.strictEqual(a5.body, 'secret');
  const n3 = await handle(anon, origin, store);
  assert.strictEqual(n3.body, 'anon');
  assert.strictEqual(store.size(), 2);
});

test('302 without explicit freshness is not stored; with freshness it is', async () => {
  const { store } = storeOf();
  let withFreshness = false;
  const origin = async () => ({
    status: 302,
    headers: withFreshness ? ['Cache-Control: s-maxage=30', 'Location: /x'] : ['Location: /x'],
    body: '',
  });
  const req = { method: 'GET', target: '/redir', headers: {} };
  await handle(req, origin, store);
  await handle(req, origin, store);
  assert.strictEqual(store.size(), 0);

  withFreshness = true;
  const req2 = { method: 'GET', target: '/redir2', headers: {} };
  const r3 = await handle(req2, origin, store);
  const r4 = await handle(req2, origin, store);
  assert.strictEqual(r3.hit, false);
  assert.strictEqual(r4.hit, true);
  assert.strictEqual(store.size(), 1);
});

test('illegal freshness values are neither defaults nor forever-fresh', () => {
  for (const cc of ['s-maxage=abc', 'max-age=-1', 'max-age=1.5']) {
    const resp = parseResponse({ status: 200, headers: ['Cache-Control: ' + cc], body: '' });
    assert.strictEqual(isStorable(resp, { method: 'GET', headers: {} }), false, cc);
  }
  const redir = parseResponse({
    status: 302,
    headers: ['Cache-Control: s-maxage=abc', 'Location: /x'],
    body: '',
  });
  assert.strictEqual(isStorable(redir, { method: 'GET', headers: {} }), false);
});

test('no-cache is stored but revalidated on every request', async () => {
  const { store } = storeOf();
  let calls = 0;
  const origin = async () => {
    calls += 1;
    return { status: 200, headers: ['Cache-Control: no-cache'].concat(JSON_HEADERS), body: 'v' };
  };
  const req = { method: 'GET', target: '/nc', headers: {} };
  await handle(req, origin, store);
  assert.strictEqual(store.size(), 1);
  const again = await handle(req, origin, store);
  assert.strictEqual(calls, 2);
  assert.strictEqual(again.hit, false);
});

test('Age grows and a stale entry is revalidated instead of served', async () => {
  const { clock: c, store } = storeOf();
  let calls = 0;
  const origin = async () => {
    calls += 1;
    return {
      status: 200,
      headers: ['Cache-Control: max-age=10', 'ETag: "v1"'].concat(JSON_HEADERS),
      body: 'data',
    };
  };
  const req = { method: 'GET', target: '/fresh', headers: {} };
  await handle(req, origin, store);
  c.advance(6000);
  const at6 = await handle(req, origin, store);
  assert.strictEqual(at6.hit, true);
  assert.ok(at6.headers.some((line) => /^Age: 6$/i.test(line)));
  c.advance(60000);
  const stale = await handle(req, origin, store);
  assert.strictEqual(calls, 2);
  assert.strictEqual(stale.hit, false);
});

test('a 304 merge keeps the stored Vary and Cache-Control and restarts Age', async () => {
  const { clock: c, store } = storeOf();
  let mode = 200;
  const origin = async (req) => {
    if (mode === 304) {
      assert.strictEqual(getHeader(req.headers, 'if-none-match'), '"v1"');
      return { status: 304, headers: ['ETag: "v1"', 'X-Refreshed: yes'], body: '' };
    }
    return {
      status: 200,
      headers: ['Cache-Control: max-age=10', 'Vary: X-Tenant', 'ETag: "v1"'].concat(JSON_HEADERS),
      body: 'data',
    };
  };
  const req = { method: 'GET', target: '/rev', headers: { 'X-Tenant': 'acme' } };
  await handle(req, origin, store);
  c.advance(11000);
  mode = 304;
  const revalidated = await handle(req, origin, store);
  assert.strictEqual(revalidated.revalidated, true);
  assert.strictEqual(revalidated.body, 'data');
  const merged = revalidated.headers.join('\n');
  assert.ok(/^Vary: X-Tenant$/im.test(merged));
  assert.ok(/^Cache-Control: max-age=10$/im.test(merged));
  assert.ok(/^X-Refreshed: yes$/im.test(merged));
  assert.ok(revalidated.headers.some((line) => /^Age: 0$/i.test(line)));
  const entry = store.lookup(req);
  assert.notStrictEqual(entry, null);
  assert.strictEqual(entry.vary.join(','), 'x-tenant');
});

test('prefix purge never crosses resources or tenants', () => {
  const { store } = storeOf();
  const req = { method: 'GET', target: '/api/v1/invoices', headers: {} };
  const entryA = { status: 200, lines: [], headers: {}, body: '' };
  const entryB = { status: 200, lines: [], headers: {}, body: '' };
  store.put('GET /api/v1/invoices x-tenant:a', req, entryA, ['x-tenant'], 60);
  store.put('GET /api/v1/invoices x-tenant:b', req, entryB, ['x-tenant'], 60);
  store.put('GET /api/v1/invoices-other', req, entryA, [], 60);
  store.put('GET /api/v1/invoices', req, entryA, [], 60);

  // A bare URL prefix only reaches unvaried entries at a path boundary; it
  // cannot touch the varied tenant entries or a different resource.
  const removed = store.purge('/api/v1/invoices');

  assert.strictEqual(removed, 1);
  assert.strictEqual(store.size(), 3);
  assert.strictEqual(store.get('GET /api/v1/invoices'), null);

  assert.strictEqual(store.purge('GET /api/v1/invoices x-tenant:a'), 1);
  assert.strictEqual(store.get('GET /api/v1/invoices x-tenant:b') !== null, true);
  assert.strictEqual(store.get('GET /api/v1/invoices-other') !== null, true);

  // The hyphenated resource is a different path segment: full-key purge of
  // the invoices collection must not reach it.
  assert.strictEqual(store.purge('GET /api/v1/invoices'), 0);
  assert.strictEqual(store.get('GET /api/v1/invoices-other') !== null, true);
});

test('an in-flight fetch cannot resurrect an entry after purge', async () => {
  const { store } = storeOf();
  let release;
  const gate = new Promise((resolve) => { release = resolve; });
  const origin = async () => {
    await gate;
    return {
      status: 200,
      headers: ['Cache-Control: max-age=60'].concat(JSON_HEADERS),
      body: 'stale',
    };
  };
  const req = { method: 'GET', target: '/purged', headers: {} };
  const inflight = handle(req, origin, store);
  await Promise.resolve();
  store.purge('GET /purged');
  release();
  await inflight;
  assert.strictEqual(store.size(), 0);
  assert.strictEqual(store.get('GET /purged'), null);
});

test('a Range request never receives a cached 206 partial body', async () => {
  const { store } = storeOf();
  let calls = 0;
  const origin = async (req) => {
    calls += 1;
    const range = getHeader(req.headers, 'range');
    if (range === 'bytes=0-3') {
      return {
        status: 206,
        headers: ['Cache-Control: max-age=60', 'Content-Range: bytes 0-3/100'],
        body: 'part',
      };
    }
    return {
      status: 200,
      headers: ['Cache-Control: max-age=60'].concat(JSON_HEADERS),
      body: 'full-body',
    };
  };
  await handle(
    { method: 'GET', target: '/file', headers: { Range: 'bytes=0-3' } },
    origin,
    store
  );
  const otherRange = await handle(
    { method: 'GET', target: '/file', headers: { Range: 'bytes=4-7' } },
    origin,
    store
  );
  assert.strictEqual(otherRange.status, 200);
  assert.strictEqual(otherRange.body, 'full-body');
  assert.strictEqual(otherRange.hit, false);
  const sameRange = await handle(
    { method: 'GET', target: '/file', headers: { Range: 'bytes=0-3' } },
    origin,
    store
  );
  assert.strictEqual(sameRange.status, 206);
  assert.strictEqual(sameRange.body, 'part');
  assert.strictEqual(calls, 2);

  // Once the stored 206 goes stale, a full 200 from the origin must replace
  // it rather than leave a half-body entry that later requests could hit.
  const { clock: c2, store: store2 } = storeOf();
  let phase = 206;
  const origin2 = async () => phase === 206
    ? {
        status: 206,
        headers: ['Cache-Control: max-age=10', 'Content-Range: bytes 0-3/100'],
        body: 'part',
      }
    : { status: 200, headers: ['Cache-Control: max-age=60'].concat(JSON_HEADERS), body: 'full' };
  const rangeReq = { method: 'GET', target: '/file2', headers: { Range: 'bytes=0-3' } };
  await handle(rangeReq, origin2, store2);
  c2.advance(11000);
  phase = 200;
  const replaced = await handle(rangeReq, origin2, store2);
  assert.strictEqual(replaced.status, 200);
  assert.strictEqual(store2.size(), 0);
});
