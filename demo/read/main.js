'use strict';

const fs = require('node:fs');
const path = require('node:path');

const { readSecret } = require('../../src/client');
const { LeaseCache } = require('../../src/cache/leases');
const { createFakeClient } = require('../../fixtures/fake-client');

const fixturesDir = path.join(__dirname, '..', '..', 'fixtures');

function loadLines(file) {
  return fs
    .readFileSync(path.join(fixturesDir, file), 'utf8')
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean);
}

function loadGrants() {
  return JSON.parse(fs.readFileSync(path.join(fixturesDir, 'grants.json'), 'utf8'));
}

/**
 * Map a reference to the identity that owns it, using the fixture grants.
 */
function identityFor(grants, ref) {
  const rest = ref.replace(/^vaultpin:\/\//, '');
  const tenant = rest.split('/')[0];
  for (const [name, identity] of Object.entries(grants.identities)) {
    if (identity.tenant !== tenant) {
      continue;
    }
    return { name, ...identity };
  }
  return null;
}

async function main() {
  const refs = loadLines('refs.txt');
  const grants = loadGrants();
  const client = createFakeClient(require('../../fixtures/vault.json').responses);
  const cache = new LeaseCache();
  const records = [];
  const logger = {
    info(record) {
      records.push(record);
    },
  };

  const lines = [];
  for (const ref of refs) {
    const identity = identityFor(grants, ref);
    if (!identity) {
      lines.push(ref + ' => no matching identity');
      continue;
    }
    try {
      const result = await readSecret(ref, {
        identity,
        client,
        cache,
        logger,
        fields: ['username', 'password'],
      });
      const summary = Object.keys(result)
        .filter((field) => field !== '__raw')
        .sort()
        .join(',');
      lines.push(ref + ' => ' + summary);
    } catch (err) {
      lines.push(ref + ' => ' + err.code + ': ' + err.message);
    }
  }

  process.stdout.write(lines.join('\n') + '\n');
  process.stdout.write('log records: ' + records.length + '\n');
}

main().catch((err) => {
  process.stderr.write(String(err && err.stack ? err.stack : err) + '\n');
  process.exitCode = 1;
});
