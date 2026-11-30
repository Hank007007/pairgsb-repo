'use strict';

const CRLF = Buffer.from('\r\n', 'ascii');
const MAX_COMMAND_BYTES = 64 * 1024;

function byteLen(value) {
  return Buffer.byteLength(String(value), 'utf8');
}

function encodeBulk(value) {
  const text = String(value);
  const header = Buffer.from(`$${text.length}\r\n`, 'utf8');
  return Buffer.concat([header, Buffer.from(text, 'utf8'), CRLF]);
}

function encodeCommand(args) {
  const parts = args.map((arg) => String(arg));
  const inline = parts.join(' ');

  if (inline.length < 64) {
    return Buffer.from(`${inline}\r\n`, 'utf8');
  }

  const chunks = [Buffer.from(`*${parts.length}\r\n`, 'utf8')];
  let total = chunks[0].length;

  for (const part of parts) {
    const bulk = encodeBulk(part);
    total += bulk.length;
    chunks.push(bulk);
  }

  if (total > MAX_COMMAND_BYTES) {
    throw new Error('command exceeds the 64KB limit');
  }

  return Buffer.concat(chunks);
}

module.exports = {
  encodeCommand,
  encodeBulk,
  byteLen,
};
