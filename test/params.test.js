import test from 'node:test';
import assert from 'node:assert/strict';

import { compilePattern } from '../lib/compile.js';
import { decodeParams } from '../lib/params.js';

test('decodes a plain parameter segment', () => {
  const compiled = compilePattern('/users/:id');
  const match = compiled.regexp.exec('/users/42');
  const decoded = decodeParams(match, compiled.keys);
  assert.equal(decoded.ok, true);
  assert.equal(decoded.params.id, '42');
});

test('returns each parameter under its own name', () => {
  const compiled = compilePattern('/teams/:teamId/members/:memberId');
  const match = compiled.regexp.exec('/teams/core/members/7');
  const decoded = decodeParams(match, compiled.keys);
  assert.equal(decoded.ok, true);
  assert.equal(decoded.params.teamId, 'core');
  assert.equal(decoded.params.memberId, '7');
});

test('joins wildcard segments back into a path', () => {
  const compiled = compilePattern('/assets/*rest');
  const match = compiled.regexp.exec('/assets/css/app.css');
  const decoded = decodeParams(match, compiled.keys);
  assert.equal(decoded.ok, true);
  assert.equal(decoded.params.rest, 'css/app.css');
});

test('reports a malformed percent escape as a failed decode', () => {
  const compiled = compilePattern('/users/:id');
  const match = compiled.regexp.exec('/users/%ZZ');
  const decoded = decodeParams(match, compiled.keys);
  assert.equal(decoded.ok, false);
  assert.equal(decoded.params, null);
});
