'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { buildOp } = require('../src/ops/build');
const { encodeCommand } = require('../src/wire/encode');

const batchDir = path.join(__dirname, '..', 'fixtures', 'batches');
const DEFAULT_TENANT = 'acme';

// Print a RESP byte stream in a human-readable one-frame-per-line form:
//   *N GET t:acme:session:9f3
// Inline frames (a single line that does not start with '*') are printed as
//   inline <text>
function readable(bytes) {
  const text = Buffer.isBuffer(bytes) ? bytes.toString('utf8') : String(bytes);
  const lines = [];
  let cursor = 0;

  while (cursor < text.length) {
    const end = text.indexOf('\r\n', cursor);
    if (end === -1) {
      lines.push(`<truncated> ${JSON.stringify(text.slice(cursor))}`);
      break;
    }
    const header = text.slice(cursor, end);
    cursor = end + 2;

    if (!header.startsWith('*')) {
      lines.push(`inline ${JSON.stringify(header)}`);
      continue;
    }

    const count = Number(header.slice(1));
    const parts = [];
    for (let i = 0; i < count; i += 1) {
      const lenEnd = text.indexOf('\r\n', cursor);
      if (lenEnd === -1) {
        parts.push('<truncated>');
        break;
      }
      const len = Number(text.slice(cursor + 1, lenEnd));
      const bodyStart = lenEnd + 2;
      parts.push(JSON.stringify(text.slice(bodyStart, bodyStart + len)));
      cursor = bodyStart + len + 2;
    }
    lines.push(`*${count} ${parts.join(' ')}`);
  }

  return lines;
}

function loadBatches() {
  return fs
    .readdirSync(batchDir)
    .filter((name) => name.endsWith('.json'))
    .sort()
    .map((name) => ({
      name,
      commands: JSON.parse(fs.readFileSync(path.join(batchDir, name), 'utf8')),
    }));
}

function replayOne(name, commands, tenant) {
  const list = Array.isArray(commands) ? commands : [commands];
  const wire = Buffer.concat(list.map((command) => encodeCommand(buildOp(command, tenant))));
  const lines = readable(wire);

  console.log(`== ${name} (tenant=${tenant}, commands=${list.length}) ==`);
  for (const line of lines) {
    console.log(line);
  }
  console.log('');
  return { wire, lines };
}

function main() {
  const tenant = process.argv[2] || DEFAULT_TENANT;
  const results = [];

  for (const batch of loadBatches()) {
    results.push({ name: batch.name, ...replayOne(batch.name, batch.commands, tenant) });
  }

  return results;
}

if (require.main === module) {
  main();
}

module.exports = {
  readable,
  replayOne,
  loadBatches,
  DEFAULT_TENANT,
};
