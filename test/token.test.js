import { test } from 'node:test';
import assert from 'node:assert/strict';

import { issueCode, clearCodes } from '../src/authorize/code.js';
import { redeem } from '../src/token/redeem.js';
import { pkcePair } from '../support/helpers.js';

test('redeems a freshly issued authorization code', () => {
  clearCodes();
  const { verifier, challenge } = pkcePair();
  const record = issueCode({
    client_id: 'demo-public',
    user_id: 'carol',
    scopes: ['profile'],
    redirect_uri: 'https://app.example.com/cb',
    code_challenge: challenge,
    code_challenge_method: 'S256',
  });

  const result = redeem({
    grant_type: 'authorization_code',
    code: record.code,
    client_id: 'demo-public',
    redirect_uri: 'https://app.example.com/cb',
    code_verifier: verifier,
  });

  assert.equal(result.ok, true);
  assert.equal(result.status, 200);
  assert.equal(result.body.token_type, 'Bearer');
  assert.equal(result.body.scope, 'profile');
});

test('rejects an unknown grant type', () => {
  const result = redeem({ grant_type: 'password', code: 'nope' });
  assert.equal(result.ok, false);
  assert.equal(result.status, 400);
  assert.equal(result.body.error, 'unsupported_grant_type');
});
