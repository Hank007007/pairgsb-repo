'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { buildIdentityHeaders } = require('../lib/headers/forward');

test('buildIdentityHeaders renders the subject, scopes and route identity', () => {
  const headers = buildIdentityHeaders(
    { sub: 'alice', scope: 'repo:read admin:read' },
    { id: 'admin-get', audience: 'svc-api' },
  );
  assert.equal(headers['X-User-Id'], 'alice');
  assert.equal(headers['X-Scopes'], 'admin:read repo:read');
  assert.equal(headers['X-Route-Id'], 'admin-get');
  assert.equal(headers['X-Audience'], 'svc-api');
});
