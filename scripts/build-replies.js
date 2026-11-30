'use strict';

// Generates the upstream reply byte samples under fixtures/replies/.
// Each sample is written as raw RESP bytes so tests can feed them to decodeReply.

const fs = require('node:fs');
const path = require('node:path');

const outDir = path.join(__dirname, '..', 'fixtures', 'replies');
fs.mkdirSync(outDir, { recursive: true });

const CRLF = '\r\n';

function bulk(value) {
  return `$${Buffer.byteLength(value, 'utf8')}${CRLF}${value}${CRLF}`;
}

function array(items) {
  return `*${items.length}${CRLF}${items.join('')}`;
}

function integer(value) {
  return `:${value}${CRLF}`;
}

function status(value) {
  return `+${value}${CRLF}`;
}

function error(value) {
  return `-${value}${CRLF}`;
}

const samples = {
  'simple-string.raw': bulk('foo'),
  'multi-bulk.raw': bulk('alice') + bulk('bob'),
  'null-and-empty.raw': '$-1' + CRLF + bulk(''),
  'mget-with-null.raw': array([bulk('alice'), '$-1' + CRLF, bulk('bob')]),
  'scan-array.raw': array([
    bulk('0'),
    array([bulk('t:acme:sess:001'), bulk('t:acme:sess:002'), bulk('t:acme:sess:003')]),
  ]),
  'error-wrongtype.raw': error(
    'WRONGTYPE Operation against a key holding the wrong kind of value',
  ),
  'error-noauth.raw': error('NOAUTH Authentication required.'),
  'error-err.raw': error("ERR unknown command 'GETT'"),
  'status-ok.raw': status('OK'),
  'integer.raw': integer(2),
  'mixed-batch.raw': bulk('alice') + status('OK') + integer(1),
};

for (const [name, content] of Object.entries(samples)) {
  fs.writeFileSync(path.join(outDir, name), Buffer.from(content, 'utf8'));
}

console.log(`wrote ${Object.keys(samples).length} reply samples to fixtures/replies/`);
