'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const { loadPolicy } = require('../lib/policy/load');
const { matchRoute } = require('../lib/route/match');

const POLICIES = path.join(__dirname, '..', 'testdata', 'policies.json');
const KEYS = path.join(__dirname, '..', 'testdata', 'keys');

test('the ping route is loaded from the sample policy', () => {
  const policy = loadPolicy(POLICIES, KEYS);
  assert.equal(policy.version, 1);
  assert.ok(policy.routes.length >= 1);

  const ping = policy.routes.find((r) => r.id === 'ping');
  assert.ok(ping, 'ping route is present');
  assert.equal(ping.prefix, '/v1/ping');
  assert.equal(ping.method, 'GET');
});

test('GET /v1/ping matches the ping route', () => {
  const policy = loadPolicy(POLICIES, KEYS);
  const route = matchRoute(policy.routes, '/v1/ping', 'GET');
  assert.ok(route);
  assert.equal(route.id, 'ping');
});
