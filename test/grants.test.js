'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const {
  createGrants,
  addShare,
  addRevocation,
  setMember,
  resolveRole,
} = require('../src/authz/grants');

const NOW = 1_800_000_000_000;

test('a member with owner role resolves to owner', () => {
  const grants = createGrants({ members: { 'u-1': 'owner' } });
  const result = resolveRole(grants, 'u-1', 'doc-1', 'body/2/section/14', NOW);
  assert.equal(result.role, 'owner');
});

test('a member with editor role resolves to editor inside the document', () => {
  const grants = createGrants({ members: { 'u-2': 'editor' } });
  const result = resolveRole(grants, 'u-2', 'doc-1', 'body/2', NOW);
  assert.equal(result.role, 'editor');
});

test('a single unexpired share grants its role', () => {
  const grants = createGrants({
    shares: [
      {
        docId: 'doc-1',
        grantee: 'u-3',
        role: 'commenter',
        path: 'body/2/section/14',
        expiresAt: NOW + 60_000,
      },
    ],
  });
  const result = resolveRole(grants, 'u-3', 'doc-1', 'body/2/section/14/paragraph/3', NOW);
  assert.equal(result.role, 'commenter');
});

test('an unknown actor has no role', () => {
  const grants = createGrants({});
  const result = resolveRole(grants, 'u-unknown', 'doc-1', 'body/2', NOW);
  assert.equal(result.role, null);
});

test('adding a share bumps the grants version', () => {
  const grants = createGrants({});
  const before = grants.version;
  addShare(grants, {
    docId: 'doc-1',
    grantee: 'u-3',
    role: 'viewer',
    path: 'body/2',
    expiresAt: NOW + 60_000,
  });
  assert.equal(grants.version, before + 1);
});

test('adding a revocation bumps the grants version', () => {
  const grants = createGrants({});
  const before = grants.version;
  addRevocation(grants, { docId: 'doc-1', actor: 'u-2', path: 'body/2/section/14' });
  assert.equal(grants.version, before + 1);
});

test('changing a member role bumps the grants version', () => {
  const grants = createGrants({ members: { 'u-2': 'viewer' } });
  const before = grants.version;
  setMember(grants, 'u-2', 'editor');
  assert.equal(grants.version, before + 1);
  assert.equal(grants.members['u-2'], 'editor');
});
