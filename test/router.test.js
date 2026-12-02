import test from 'node:test';
import assert from 'node:assert/strict';

import { Router } from '../lib/router.js';
import { RegistrationError } from '../lib/errors.js';

function handlerFor(name) {
  return () => name;
}

test('dispatches a static path to its handler', () => {
  const router = new Router();
  router.register({
    tenant: 'acme',
    host: 'acme.test',
    method: 'GET',
    pattern: '/health',
    handler: handlerFor('health'),
  });

  const result = router.dispatch({ host: 'acme.test', method: 'GET', path: '/health' });
  assert.ok(result);
  assert.equal(result.handler(), 'health');
  assert.deepEqual({ ...result.params }, {});
});

test('dispatches a single parameter route', () => {
  const router = new Router();
  router.register({
    tenant: 'acme',
    host: 'acme.test',
    method: 'GET',
    pattern: '/users/:id',
    handler: handlerFor('user'),
  });

  const result = router.dispatch({ host: 'acme.test', method: 'GET', path: '/users/42' });
  assert.ok(result);
  assert.equal(result.params.id, '42');
  assert.equal(result.route.tenant, 'acme');
  assert.equal(result.route.pattern, '/users/:id');
});

test('compares the request method case-insensitively', () => {
  const router = new Router();
  router.register({
    tenant: 'acme',
    host: 'acme.test',
    method: 'post',
    pattern: '/orders',
    handler: handlerFor('order'),
  });

  const result = router.dispatch({ host: 'acme.test', method: 'POST', path: '/orders' });
  assert.ok(result);
  assert.equal(result.handler(), 'order');
});

test('returns null when no route accepts the request', () => {
  const router = new Router();
  router.register({
    tenant: 'acme',
    host: 'acme.test',
    method: 'GET',
    pattern: '/health',
    handler: handlerFor('health'),
  });

  assert.equal(router.dispatch({ host: 'acme.test', method: 'GET', path: '/missing' }), null);
  assert.equal(router.dispatch({ host: 'acme.test', method: 'POST', path: '/health' }), null);
});

test('keeps routes registered by different tenants', () => {
  const router = new Router();
  router.register({
    tenant: 'acme',
    host: 'acme.test',
    method: 'GET',
    pattern: '/health',
    handler: handlerFor('acme-health'),
  });
  router.register({
    tenant: 'globex',
    host: 'globex.test',
    method: 'GET',
    pattern: '/status',
    handler: handlerFor('globex-status'),
  });

  assert.equal(router.size, 2);
  assert.equal(router.dispatch({ host: 'globex.test', method: 'GET', path: '/status' }).handler(), 'globex-status');
});

test('rejects a registration without a handler', () => {
  const router = new Router();
  assert.throws(
    () => router.register({ tenant: 'acme', host: 'acme.test', method: 'GET', pattern: '/health' }),
    RegistrationError,
  );
  assert.equal(router.size, 0);
});

test('rejects a structurally invalid pattern at registration', () => {
  const router = new Router();
  assert.throws(
    () => router.register({
      tenant: 'acme',
      host: 'acme.test',
      method: 'GET',
      pattern: 'users/:id',
      handler: handlerFor('user'),
    }),
    RegistrationError,
  );
  assert.equal(router.size, 0);
});

test('rejects a pattern that places a wildcard before the final segment', () => {
  const router = new Router();
  assert.throws(
    () => router.register({
      tenant: 'acme',
      host: 'acme.test',
      method: 'GET',
      pattern: '/files/*rest/edit',
      handler: handlerFor('file'),
    }),
    RegistrationError,
  );
});
