import { test } from 'node:test';
import assert from 'node:assert/strict';

import { matchRedirectUri } from '../src/authorize/redirect.js';

const registered = ['https://app.example.com/cb'];

test('matches an identically registered redirect_uri', () => {
  assert.equal(matchRedirectUri(registered, 'https://app.example.com/cb'), 'https://app.example.com/cb');
});

test('does not match a URI from a different host', () => {
  assert.equal(matchRedirectUri(registered, 'https://other.example.com/cb'), undefined);
});
