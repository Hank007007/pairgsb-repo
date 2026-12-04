'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { createGrants } = require('../src/authz/grants');
const { createGateway } = require('../src/gateway/handler');
const { AuditLog } = require('../src/audit/log');

const NOW = 1_800_000_000_000;

function makeGateway(grants) {
  return createGateway({
    grants,
    audit: new AuditLog(),
    now: () => NOW,
  });
}

function insertOp(overrides) {
  return Object.assign(
    {
      opId: 'op-1',
      docId: 'doc-1',
      actor: 'u-1',
      type: 'insert',
      path: 'body/2/section/14/paragraph/3',
      parentPath: null,
      seq: 1,
    },
    overrides
  );
}

test('an owner can edit body content', () => {
  const grants = createGrants({ members: { 'u-1': 'owner' } });
  const gateway = makeGateway(grants);

  const result = gateway.handleOp(insertOp());

  assert.equal(result.accepted, true);
  assert.equal(result.decision.role, 'owner');
  assert.equal(result.decision.requiredRole, 'editor');
  assert.equal(gateway.changeLog.length, 1);
});

test('an editor can edit a single node path', () => {
  const grants = createGrants({ members: { 'u-2': 'editor' } });
  const gateway = makeGateway(grants);

  const result = gateway.handleOp(insertOp({ actor: 'u-2', path: 'body/2' }));

  assert.equal(result.accepted, true);
});

test('a batch of one allowed operation is accepted', () => {
  const grants = createGrants({ members: { 'u-1': 'owner' } });
  const gateway = makeGateway(grants);

  const result = gateway.handleBatch([insertOp()]);

  assert.equal(result.accepted, true);
  assert.equal(result.acceptedOps.length, 1);
  assert.equal(result.rejected.length, 0);
  assert.equal(gateway.changeLog.length, 1);
});

test('an accepted operation is written to the audit log', () => {
  const grants = createGrants({ members: { 'u-1': 'owner' } });
  const gateway = makeGateway(grants);

  gateway.handleOp(insertOp());

  const entries = gateway.audit.entries();
  assert.equal(entries.length, 1);
  assert.equal(entries[0].kind, 'op');
  assert.equal(entries[0].allowed, true);
  assert.equal(entries[0].actor, 'u-1');
});

test('a batch is recorded in the audit log', () => {
  const grants = createGrants({ members: { 'u-1': 'owner' } });
  const gateway = makeGateway(grants);

  gateway.handleBatch([insertOp()]);

  const batchEntries = gateway.audit.entries().filter((entry) => entry.kind === 'batch');
  assert.equal(batchEntries.length, 1);
  assert.equal(batchEntries[0].accepted, true);
  assert.equal(batchEntries[0].size, 1);
});
