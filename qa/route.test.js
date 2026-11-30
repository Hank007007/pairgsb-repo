'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const { loadPolicy } = require('../lib/policy/load');
const { matchRoute } = require('../lib/route/match');

const POLICIES = path.join(__dirname, '..', 'testdata', 'policies.json');
const KEYS = path.join(__dirname, '..', 'testdata', 'keys');

function policy() {
  return loadPolicy(POLICIES, KEYS);
}

test('a concrete method route wins over the wildcard for the same prefix', () => {
  const route = matchRoute(policy().routes, '/v1/admin', 'GET');
  assert.equal(route.id, 'admin-get');
});

test('the wildcard route still matches a method without a concrete entry', () => {
  const route = matchRoute(policy().routes, '/v1/admin', 'POST');
  assert.equal(route.id, 'admin-any');
});

test('request methods are normalised to upper case before comparison', () => {
  const route = matchRoute(policy().routes, '/v1/admin', 'get');
  assert.equal(route.id, 'admin-get');
});

test('prefix matching respects whole path segments', () => {
  assert.equal(matchRoute(policy().routes, '/v1/adminx', 'GET'), null);
  assert.equal(matchRoute(policy().routes, '/v1/administrator', 'GET'), null);
  assert.equal(matchRoute(policy().routes, '/v1/admin2/users', 'GET'), null);
});

test('a prefix matches the path itself, a trailing slash and a sub-path', () => {
  assert.equal(matchRoute(policy().routes, '/v1/admin', 'POST').id, 'admin-any');
  assert.equal(matchRoute(policy().routes, '/v1/admin/', 'POST').id, 'admin-any');
  assert.equal(matchRoute(policy().routes, '/v1/admin/users', 'POST').id, 'admin-any');
});

test('the longest segment prefix wins', () => {
  const routes = [
    { id: 'root', prefix: '/', method: '*', scopes: [] },
    { id: 'admin', prefix: '/v1/admin', method: '*', scopes: [] },
  ];
  assert.equal(matchRoute(routes, '/v1/admin/users', 'GET').id, 'admin');
  assert.equal(matchRoute(routes, '/v1/other', 'GET').id, 'root');
});

test('an unmatched path has no route', () => {
  assert.equal(matchRoute(policy().routes, '/v1/nope', 'GET'), null);
});
