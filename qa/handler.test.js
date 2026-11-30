'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const { loadPolicy } = require('../lib/policy/load');
const { DecisionCache } = require('../lib/decision/cache');
const { handleAuthz } = require('../lib/server/handler');
const { makeKeyPair, signToken, claimsFor } = require('../test/helpers');

const POLICIES = path.join(__dirname, '..', 'testdata', 'policies.json');
const KEYS = path.join(__dirname, '..', 'testdata', 'keys');

function buildStore(keyPair) {
  const policy = loadPolicy(POLICIES, KEYS);
  return { current: { ...policy, keys: { 'rsa-1': keyPair.publicPem } } };
}

function rsaPair() {
  const keyPair = makeKeyPair('rsa');
  keyPair.kid = 'rsa-1';
  return keyPair;
}

async function call(store, request, extra = {}) {
  return handleAuthz({
    request,
    store,
    cache: new DecisionCache(),
    ...extra,
  });
}

test('client supplied identity headers are stripped and authoritative ones written', async () => {
  const keyPair = rsaPair();
  const store = buildStore(keyPair);
  const token = signToken(claimsFor('alice', { scope: 'admin:read' }), keyPair);

  const result = await call(store, {
    method: 'GET',
    path: '/v1/admin',
    headers: {
      'x-user-id': 'mallory',
      'x-audience': 'forged',
      'X-Scopes': 'evil:scope',
      'x-route-id': 'made-up',
      'x-trace-id': 'kept',
    },
    token,
  });

  assert.equal(result.status, 200);
  assert.equal(result.headers['X-User-Id'], 'alice');
  assert.equal(result.headers['X-Audience'], 'svc-api');
  assert.equal(result.headers['X-Route-Id'], 'admin-get');
  assert.equal(result.headers['X-Scopes'], 'admin:read');
  assert.equal(result.headers['x-trace-id'], 'kept');
  for (const name of Object.keys(result.headers)) {
    if (name.toLowerCase() === 'x-user-id') assert.equal(result.headers[name], 'alice');
  }
});

test('a path absent from the policy is denied with no identity headers', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/nope',
    headers: {},
    token: signToken(claimsFor('alice'), keyPair),
  });
  assert.equal(result.status, 403);
  assert.equal(result.decision, 'deny');
  assert.deepEqual(result.headers, {});
});

test('a segment-overlap path does not enter the admin route', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/adminx',
    headers: {},
    token: signToken(claimsFor('alice', { scope: 'admin:read' }), keyPair),
  });
  assert.equal(result.status, 403);
  assert.equal(result.reason, 'no_route');
});

test('a garbage token is a 401 failure, not an anonymous allow', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/ping',
    headers: {},
    token: 'not-a-jwt',
  });
  assert.equal(result.status, 401);
  assert.deepEqual(result.headers, {});
});

test('a denied subject is forbidden even with the required scope', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'POST',
    path: '/v1/admin',
    headers: {},
    token: signToken(claimsFor('blocked-user', { scope: 'admin:read' }), keyPair),
  });
  assert.equal(result.status, 403);
  assert.equal(result.reason, 'subject_denied');
  assert.deepEqual(result.headers, {});
});

test('a token audience that does not exactly match the route is forbidden', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/ping',
    headers: {},
    token: signToken(claimsFor('alice', { aud: ['other-svc'] }), keyPair),
  });
  assert.equal(result.status, 403);
  assert.equal(result.reason, 'audience_mismatch');
});

test('an exact scope requirement is satisfied by the matching token', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/repo',
    headers: {},
    token: signToken(claimsFor('alice', { scope: 'repo:read' }), keyPair),
  });
  assert.equal(result.status, 200);
});

test('repo:read does not satisfy a repo:readwrite requirement', async () => {
  const keyPair = rsaPair();
  const base = loadPolicy(POLICIES, KEYS);
  const store = {
    current: {
      ...base,
      keys: { 'rsa-1': keyPair.publicPem },
      routes: base.routes.map((route) =>
        route.id === 'repo' ? { ...route, scopes: ['repo:readwrite'] } : route),
    },
  };
  const result = await call(store, {
    method: 'GET',
    path: '/v1/repo',
    headers: {},
    token: signToken(claimsFor('alice', { scope: 'repo:read' }), keyPair),
  });
  assert.equal(result.status, 403);
  assert.equal(result.reason, 'insufficient_scope');
});

test('space separated scopes on an otherwise valid token are accepted', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/admin',
    headers: {},
    token: signToken(
      claimsFor('alice', { scope: 'admin:read repo:read' }),
      keyPair,
    ),
  });
  assert.equal(result.status, 200);
  assert.equal(result.headers['X-Scopes'], 'admin:read repo:read');
});

test('an upstream authorizer timeout fails closed with 503', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/ping',
    headers: {},
    token: signToken(claimsFor('alice'), keyPair),
  }, {
    timeoutMs: 20,
    authorizer: () => new Promise(() => {}),
  });
  assert.equal(result.status, 503);
  assert.equal(result.decision, 'error');
  assert.deepEqual(result.headers, {});
});

test('an upstream authorizer error fails closed with 503', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/ping',
    headers: {},
    token: signToken(claimsFor('alice'), keyPair),
  }, {
    authorizer: async () => {
      throw new Error('boom');
    },
  });
  assert.equal(result.status, 503);
});

test('an upstream deny produces 403 with no identity headers', async () => {
  const keyPair = rsaPair();
  const result = await call(buildStore(keyPair), {
    method: 'GET',
    path: '/v1/ping',
    headers: {},
    token: signToken(claimsFor('alice'), keyPair),
  }, {
    authorizer: async () => false,
  });
  assert.equal(result.status, 403);
  assert.deepEqual(result.headers, {});
});

test('cache entries are not shared across methods or scope sets', async () => {
  const keyPair = rsaPair();
  const cache = new DecisionCache();
  const base = {
    store: buildStore(keyPair),
    cache,
  };
  const narrow = signToken(claimsFor('alice', { scope: 'admin:read' }), keyPair);

  const first = await handleAuthz({
    ...base,
    request: { method: 'GET', path: '/v1/admin', headers: {}, token: narrow },
    authorizer: async () => true,
  });
  assert.equal(first.status, 200);

  const otherMethod = await handleAuthz({
    ...base,
    request: { method: 'POST', path: '/v1/admin', headers: {}, token: narrow },
    authorizer: async () => {
      throw new Error('must recompute for a different method');
    },
  });
  assert.equal(otherMethod.status, 503);

  const broad = signToken(
    claimsFor('alice', { scope: 'admin:read repo:read' }),
    keyPair,
  );
  const otherScopes = await handleAuthz({
    ...base,
    request: { method: 'GET', path: '/v1/admin', headers: {}, token: broad },
    authorizer: async () => {
      throw new Error('must recompute for a different scope set');
    },
  });
  assert.equal(otherScopes.status, 503);
});
