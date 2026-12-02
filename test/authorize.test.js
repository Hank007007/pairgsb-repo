import { test } from 'node:test';
import assert from 'node:assert/strict';

import { validate, parseScope } from '../src/authorize/request.js';
import { handleAuthorize, handleConsentSubmission } from '../src/authorize/handler.js';
import { clearCodes } from '../src/authorize/code.js';
import { clearConsents, getConsent } from '../src/authorize/consent.js';
import { createSession, clearSessions } from '../src/sessions.js';
import { resetClients } from '../src/clients.js';
import { baseParams, pkcePair } from '../support/helpers.js';

test('accepts a registered exact redirect_uri', () => {
  const result = validate(baseParams());
  assert.equal(result.ok, true);
  assert.equal(result.request.redirect_uri, 'https://app.example.com/cb');
  assert.equal(result.request.client_id, 'demo-public');
});

test('accepts response_type=code', () => {
  const result = validate(baseParams({ response_type: 'code' }));
  assert.equal(result.ok, true);
});

test('accepts a request carrying an S256 PKCE challenge', () => {
  const { challenge } = pkcePair();
  const result = validate(baseParams({
    code_challenge: challenge,
    code_challenge_method: 'S256',
  }));
  assert.equal(result.ok, true);
  assert.equal(result.request.code_challenge, challenge);
  assert.equal(result.request.code_challenge_method, 'S256');
});

test('resolves scopes from the registered default when scope is absent', () => {
  const result = validate(baseParams({ scope: undefined }));
  assert.equal(result.ok, true);
  assert.deepEqual(result.request.scopes, ['profile']);
});

test('parseScope splits, trims, and de-duplicates tokens', () => {
  assert.deepEqual(parseScope('profile  email profile'), ['profile', 'email']);
  assert.deepEqual(parseScope(undefined), []);
});

test('shows the consent page on first approval and does not record consent yet', () => {
  clearSessions();
  clearConsents();
  clearCodes();
  resetClients();

  const session = createSession('alice');
  const response = handleAuthorize(baseParams(), { sessionId: session.id });

  assert.equal(response.status, 200);
  assert.match(response.headers['content-type'], /text\/html/);
  assert.match(response.body, /Authorize/);
  assert.equal(getConsent('demo-public', 'alice'), undefined);
});

test('returns state unchanged in the successful authorization response', () => {
  clearSessions();
  clearConsents();
  clearCodes();
  resetClients();

  const session = createSession('bob');
  const params = baseParams({ state: 'abc 123 / xyz' });
  const first = handleAuthorize(params, { sessionId: session.id });
  assert.equal(first.status, 200);

  const form = new URLSearchParams({
    client_id: 'demo-public',
    redirect_uri: 'https://app.example.com/cb',
    response_type: 'code',
    scope: 'profile',
    state: 'abc 123 / xyz',
    code_challenge: params.get('code_challenge'),
    code_challenge_method: 'S256',
    decision: 'approve',
  });
  const second = handleConsentSubmission(form, { sessionId: session.id });

  assert.equal(second.status, 302);
  const location = new URL(second.headers.location);
  assert.equal(location.searchParams.get('state'), 'abc 123 / xyz');
  assert.ok(location.searchParams.get('code'));
  assert.deepEqual(getConsent('demo-public', 'bob').scopes, ['profile']);
});
