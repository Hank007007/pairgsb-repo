'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const ROOT = path.join(__dirname, '..');
const DAEMON = path.join(ROOT, 'bin', 'proxyauthd');

test('the daemon starts, loads the policy and exits cleanly', () => {
  const run = spawnSync(process.execPath, [DAEMON], { encoding: 'utf8' });
  assert.equal(run.status, 0, run.stderr);
  assert.match(run.stdout, /version=1/);
});
