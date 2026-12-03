import assert from 'node:assert/strict';
import test from 'node:test';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { createAuditLog } from '../src/audit/audit.js';

function withAuditFile(run) {
  const dir = mkdtempSync(join(tmpdir(), 'secretroll-audit-'));
  try {
    return run(join(dir, 'audit.jsonl'));
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

function readEntries(file) {
  return readFileSync(file, 'utf8')
    .split('\n')
    .filter(Boolean)
    .map((line) => JSON.parse(line));
}

test('an approval audit entry records the action and client', () => {
  withAuditFile((file) => {
    const audit = createAuditLog({ file, now: () => 0 });
    const entry = audit.record('client.approved', { clientId: 'cl_1', approvedBy: 'ops' });

    assert.equal(entry.action, 'client.approved');
    assert.equal(entry.clientId, 'cl_1');

    const [line] = readEntries(file);
    assert.equal(line.action, 'client.approved');
    assert.equal(line.approvedBy, 'ops');
    assert.equal(typeof line.ts, 'string');
  });
});

test('the audit log is append-only across entries', () => {
  withAuditFile((file) => {
    const audit = createAuditLog({ file, now: () => 0 });
    audit.record('client.approved', { clientId: 'cl_1' });
    audit.record('client.revoked', { clientId: 'cl_2' });

    const lines = readEntries(file);
    assert.equal(lines.length, 2);
    assert.deepEqual(lines.map((line) => line.action), ['client.approved', 'client.revoked']);
  });
});
