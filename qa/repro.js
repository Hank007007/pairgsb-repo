'use strict';

const path = require('node:path');
const crypto = require('node:crypto');

const { loadPolicy } = require('../lib/policy/load');
const { DecisionCache } = require('../lib/decision/cache');
const { handleAuthz } = require('../lib/server/handler');
const { makeKeyPair, signToken, claimsFor, b64url } = require('../test/helpers');

const ROOT = path.join(__dirname, '..');
const policy = loadPolicy(
  path.join(ROOT, 'testdata', 'policies.json'),
  path.join(ROOT, 'testdata', 'keys'),
);
const keyPair = makeKeyPair('rsa');
keyPair.kid = 'rsa-1';
const store = { current: { ...policy, keys: { 'rsa-1': keyPair.publicPem } } };

function token(claims, header) {
  return signToken(claimsFor(claims.sub || 'alice', claims), keyPair, header);
}

function compact(value) {
  return b64url(JSON.stringify(value));
}

async function run() {
  const results = [];
  const check = (name, condition) => results.push([condition ? 'PASS' : 'FAIL', name]);

  let result = await handleAuthz({
    request: {
      method: 'GET',
      path: '/v1/admin',
      headers: { 'x-user-id': 'mallory', 'x-audience': 'forged', 'X-Scopes': 'x', 'x-route-id': 'y' },
      token: token({ sub: 'alice', scope: 'admin:read' }),
    },
    store,
    cache: new DecisionCache(),
  });
  check('forged identity headers replaced', result.status === 200
    && result.headers['X-User-Id'] === 'alice'
    && result.headers['X-Audience'] === 'svc-api'
    && result.headers['X-Route-Id'] === 'admin-get'
    && !Object.entries(result.headers).some(([k, v]) => k.toLowerCase() === 'x-user-id' && v === 'mallory'));

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/adminx', headers: {}, token: token({ scope: 'admin:read' }) },
    store, cache: new DecisionCache(),
  });
  check('segment boundary enforced (/v1/adminx denied)', result.status === 403 && result.reason === 'no_route');

  result = await handleAuthz({
    request: { method: 'POST', path: '/v1/admin', headers: {}, token: token({ sub: 'blocked-user', scope: 'admin:read' }) },
    store, cache: new DecisionCache(),
  });
  check('deny list enforced', result.status === 403 && result.reason === 'subject_denied');

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: token({ aud: ['other-svc'] }) },
    store, cache: new DecisionCache(),
  });
  check('audience enforced', result.status === 403 && result.reason === 'audience_mismatch');

  const noneToken = `${compact({ alg: 'none', kid: 'rsa-1' })}.${compact(claimsFor('alice'))}.`;
  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: noneToken },
    store, cache: new DecisionCache(),
  });
  check('alg:none rejected', result.status === 401);

  const pem = store.current.keys['rsa-1'];
  const hsInput = `${compact({ alg: 'HS256', kid: 'rsa-1' })}.${compact(claimsFor('alice'))}`;
  const hsToken = `${hsInput}.${crypto.createHmac('sha256', pem).update(hsInput).digest('base64url')}`;
  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: hsToken },
    store, cache: new DecisionCache(),
  });
  check('HS256 with public PEM rejected', result.status === 401);

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: token({}, { kid: 'ghost' }) },
    store, cache: new DecisionCache(),
  });
  check('unknown kid rejected', result.status === 401);

  const nowSec = Math.floor(Date.now() / 1000);
  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: token({ nbf: nowSec + 3600 }) },
    store, cache: new DecisionCache(),
  });
  check('future nbf rejected', result.status === 401);

  const nowMs = 1_700_000_000_000;
  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: token({ exp: Math.floor(nowMs / 1000) }) },
    store, cache: new DecisionCache(), now: nowMs,
  });
  check('exp == now is expired', result.status === 401);

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/admin', headers: {}, token: token({ scope: 'admin:read repo:read' }) },
    store, cache: new DecisionCache(),
  });
  check('space separated scopes accepted', result.status === 200 && result.headers['X-Scopes'] === 'admin:read repo:read');

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/nope', headers: {}, token: token({}) },
    store, cache: new DecisionCache(),
  });
  check('unknown path denied', result.status === 403);

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: 'garbage' },
    store, cache: new DecisionCache(),
  });
  check('garbage token is 401', result.status === 401);

  result = await handleAuthz({
    request: { method: 'GET', path: '/v1/ping', headers: {}, token: token({}) },
    store, cache: new DecisionCache(),
    timeoutMs: 10, authorizer: () => new Promise(() => {}),
  });
  check('upstream timeout fails closed 503', result.status === 503);

  const cache = new DecisionCache();
  const shared = { store, cache };
  await handleAuthz({ ...shared, request: { method: 'GET', path: '/v1/admin', headers: {}, token: token({ scope: 'admin:read' }) }, authorizer: async () => true });
  result = await handleAuthz({
    ...shared,
    request: { method: 'POST', path: '/v1/admin', headers: {}, token: token({ scope: 'admin:read' }) },
    authorizer: async () => { throw new Error('recomputed'); },
  });
  check('method change recomputes (no shared cache entry)', result.status === 503);

  for (const [status, name] of results) console.log(`${status}  ${name}`);
  if (results.some(([status]) => status === 'FAIL')) process.exit(1);
}

run().catch((err) => {
  console.error(err);
  process.exit(1);
});
