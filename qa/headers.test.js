'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const {
  HEADER_NAMES,
  isIdentityHeader,
  sanitizeInbound,
  buildIdentityHeaders,
} = require('../lib/headers/forward');

test('identity header names compare case-insensitively', () => {
  for (const name of ['x-user-id', 'X-User-Id', 'X-USER-ID', 'X-Audience', 'x-route-id']) {
    assert.equal(isIdentityHeader(name), true);
  }
  assert.equal(isIdentityHeader('authorization'), false);
  assert.deepEqual(HEADER_NAMES, ['x-user-id', 'x-scopes', 'x-route-id', 'x-audience']);
});

test('sanitizeInbound strips every identity header regardless of case, keeping the rest', () => {
  const sanitized = sanitizeInbound({
    'x-user-id': 'mallory',
    'X-AUDIENCE': 'forged',
    'X-Scopes': ['a', 'b'],
    'X-Route-Id': 'fake',
    authorization: 'Bearer token',
    'x-trace-id': 'trace-1',
  });
  assert.deepEqual(sanitized, {
    authorization: 'Bearer token',
    'x-trace-id': 'trace-1',
  });
});

test('buildIdentityHeaders writes the four authoritative headers with sorted scopes', () => {
  const headers = buildIdentityHeaders(
    { sub: 'alice', scope: 'repo:read admin:read' },
    { id: 'admin-get', audience: 'svc-api' },
  );
  assert.deepEqual(headers, {
    'X-User-Id': 'alice',
    'X-Scopes': 'admin:read repo:read',
    'X-Route-Id': 'admin-get',
    'X-Audience': 'svc-api',
  });
});
