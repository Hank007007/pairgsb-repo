import test from 'node:test';
import assert from 'node:assert/strict';

import { Router } from '../lib/router.js';
import { RegistrationError } from '../lib/errors.js';
import { matchHost } from '../lib/host.js';
import { compilePattern } from '../lib/compile.js';
import { decodeParams } from '../lib/params.js';

function register(router, overrides = {}) {
  return router.register({
    tenant: 'acme',
    host: 'acme.example.com',
    method: 'GET',
    pattern: '/',
    handler: () => 'handler',
    ...overrides,
  });
}

function dispatch(router, path, host = 'acme.example.com') {
  return router.dispatch({ host, method: 'GET', path });
}

test('matches regex metacharacters literally', () => {
  const router = new Router();
  register(router, { pattern: '/v1/(a+)+', handler: () => 'literal' });
  register(router, { pattern: '/reports/x|y', handler: () => 'pipe' });

  const exact = dispatch(router, '/v1/(a+)+');
  assert.ok(exact);
  assert.equal(exact.handler(), 'literal');
  assert.equal(dispatch(router, '/v1/aaaa'), null);

  const piped = dispatch(router, '/reports/x|y');
  assert.ok(piped);
  assert.equal(piped.handler(), 'pipe');
  assert.equal(dispatch(router, '/reports/x'), null);
  assert.equal(dispatch(router, '/reports/y'), null);
});

test('a parameter matches only one non-empty segment', () => {
  const router = new Router();
  register(router, { pattern: '/users/:id', handler: () => 'user' });

  const match = dispatch(router, '/users/42');
  assert.ok(match);
  assert.equal(match.params.id, '42');

  assert.equal(dispatch(router, '/users/42/posts'), null);
  assert.equal(dispatch(router, '/users/'), null);
});

test('decodes parameters exactly once', () => {
  const router = new Router();
  register(router, { pattern: '/files/:name', handler: () => 'file' });
  register(router, { pattern: '/assets/*rest', handler: () => 'asset' });

  const file = dispatch(router, '/files/%252e%252e');
  assert.ok(file);
  assert.equal(file.params.name, '%2e%2e');

  const asset = dispatch(router, '/assets/%252e%252e');
  assert.ok(asset);
  assert.equal(asset.params.rest, '%2e%2e');
});

test('rejects dot segments after decoding for parameters and wildcards', () => {
  const router = new Router();
  register(router, { pattern: '/files/:name', handler: () => 'file' });
  register(router, { pattern: '/assets/*rest', handler: () => 'asset' });

  assert.equal(dispatch(router, '/files/..'), null);
  assert.equal(dispatch(router, '/files/%2e%2e'), null);
  assert.equal(dispatch(router, '/assets/..'), null);
  assert.equal(dispatch(router, '/assets/%2e%2e'), null);
  assert.equal(dispatch(router, '/assets/a/%2e%2e/b'), null);
});

test('an invalid path does not fall through to a less specific route', () => {
  const router = new Router();
  register(router, { pattern: '/files/:name', handler: () => 'param' });
  register(router, { pattern: '/files/*rest', handler: () => 'wildcard' });

  assert.equal(dispatch(router, '/files/..'), null);
  assert.equal(dispatch(router, '/files/%ZZ'), null);
});

test('decodeParams rejects dot segments directly', () => {
  const compiled = compilePattern('/files/:name');
  const match = compiled.regexp.exec('/files/%2e%2e');
  const decoded = decodeParams(match, compiled.keys);
  assert.equal(decoded.ok, false);
  assert.equal(decoded.params, null);
});

test('host matching respects labels, case, ports and subdomain wildcards', () => {
  assert.equal(matchHost('example.com', 'example.com'), true);
  assert.equal(matchHost('example.com', 'EXAMPLE.com:8443'), true);
  assert.equal(matchHost('example.com', 'evil-example.com'), false);
  assert.equal(matchHost('example.com', 'api.example.com'), false);

  assert.equal(matchHost('*.example.com', 'api.example.com'), true);
  assert.equal(matchHost('*.example.com', 'a.b.example.com'), true);
  assert.equal(matchHost('*.example.com', 'example.com'), false);
  assert.equal(matchHost('*.example.com', 'evil-example.com'), false);

  assert.equal(matchHost('*', 'anything.test'), true);
  assert.equal(matchHost('[::1]', '[::1]:8443'), true);
});

test('routes for the same path under different hosts keep their own handlers', () => {
  const router = new Router();
  register(router, { tenant: 'acme', host: 'acme.test', pattern: '/x', handler: () => 'acme' });
  register(router, { tenant: 'globex', host: 'globex.test', pattern: '/x', handler: () => 'globex' });

  assert.equal(dispatch(router, '/x', 'acme.test').handler(), 'acme');
  assert.equal(dispatch(router, '/x', 'globex.test').handler(), 'globex');
  assert.equal(dispatch(router, '/x', 'other.test'), null);
});

test('registrations with identical identity still keep their own handlers', () => {
  const router = new Router();
  register(router, { handler: () => 'first' });
  register(router, { pattern: '/', handler: () => 'second' });

  const routes = router.routes;
  assert.equal(routes[0].handler(), 'first');
  assert.equal(routes[1].handler(), 'second');
});

test('validation applies in production as well as development', () => {
  const previous = process.env.NODE_ENV;
  process.env.NODE_ENV = 'production';

  try {
    for (const pattern of ['users/:id', '/files/*rest/edit']) {
      const router = new Router();
      assert.throws(
        () => register(router, { pattern }),
        RegistrationError,
      );
      assert.equal(router.size, 0);
    }
  } finally {
    process.env.NODE_ENV = previous;
  }
});

test('static segments outrank parameters regardless of registration order', () => {
  const router = new Router();
  register(router, { pattern: '/users/:id', handler: () => 'param' });
  register(router, { pattern: '/users/me', handler: () => 'static' });

  assert.equal(dispatch(router, '/users/me').handler(), 'static');
  assert.equal(dispatch(router, '/users/42').handler(), 'param');
});

test('parameters outrank wildcards regardless of registration order', () => {
  const router = new Router();
  register(router, { pattern: '/files/*rest', handler: () => 'wildcard' });
  register(router, { pattern: '/files/:name', handler: () => 'param' });
  register(router, { pattern: '/files/readme', handler: () => 'static' });

  assert.equal(dispatch(router, '/files/readme').handler(), 'static');
  assert.equal(dispatch(router, '/files/other').handler(), 'param');
  assert.equal(dispatch(router, '/files/a/b').handler(), 'wildcard');
});

test('specificity is compared from left to right', () => {
  const router = new Router();
  register(router, { pattern: '/a/:x/c', handler: () => 'param-first' });
  register(router, { pattern: '/a/b/:y', handler: () => 'static-first' });

  assert.equal(dispatch(router, '/a/b/c').handler(), 'static-first');
});

test('registration order breaks ties between equally specific routes', () => {
  const router = new Router();
  register(router, { pattern: '/users/:id', handler: () => 'first' });
  register(router, { pattern: '/users/:name', handler: () => 'second' });

  const match = dispatch(router, '/users/42');
  assert.ok(match);
  assert.equal(match.handler(), 'first');
});
