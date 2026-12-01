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
  const buf = Buffer.isBuffer(bytes) ? bytes : Buffer.from(String(bytes), 'utf8');
  const lines = [];
  let cursor = 0;

  while (cursor < buf.length) {
    const end = buf.indexOf('\r\n', cursor);
    if (end === -1) {
      lines.push(`<truncated> ${JSON.stringify(buf.toString('utf8', cursor))}`);
      break;
    }
    const header = buf.toString('utf8', cursor, end);
    cursor = end + 2;

    if (!header.startsWith('*')) {
      lines.push(`inline ${JSON.stringify(header)}`);
      continue;
    }

    const count = Number(header.slice(1));
    const parts = [];
    for (let i = 0; i < count; i += 1) {
      const lenEnd = buf.indexOf('\r\n', cursor);
      if (lenEnd === -1) {
        parts.push('<truncated>');
        break;
      }
      const len = Number(buf.toString('ascii', cursor + 1, lenEnd));
      const bodyStart = lenEnd + 2;
      const bodyEnd = bodyStart + len;
      parts.push(JSON.stringify(buf.toString('utf8', bodyStart, bodyEnd)));
      cursor = bodyEnd + 2;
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
  const frames = [];
  const lines = [];

  for (const command of list) {
    try {
      const frame = encodeCommand(buildOp(command, tenant));
      frames.push(frame);
      lines.push(...readable(frame));
    } catch (err) {
      const code = err && err.code ? err.code : 'ERROR';
      lines.push(`rejected ${code} ${JSON.stringify(command)}`);
    }
  }

  const wire = Buffer.concat(frames);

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
