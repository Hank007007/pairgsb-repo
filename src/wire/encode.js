'use strict';

const { GatewayError } = require('../errors');

const CRLF = Buffer.from('\r\n', 'ascii');
const MAX_COMMAND_BYTES = 64 * 1024;

function byteLen(value) {
  return Buffer.byteLength(String(value), 'utf8');
}

function encodeBulk(value) {
  const body = Buffer.from(String(value), 'utf8');
  const header = Buffer.from(`$${body.length}\r\n`, 'ascii');
  return Buffer.concat([header, body, CRLF]);
}

function encodeCommand(args) {
  const parts = args.map((arg) => String(arg));
  const chunks = [Buffer.from(`*${parts.length}\r\n`, 'utf8')];
  let total = chunks[0].length;

  for (const part of parts) {
    const bulk = encodeBulk(part);
    total += bulk.length;
    if (total > MAX_COMMAND_BYTES) {
      throw new GatewayError('COMMAND_TOO_LARGE', 400, 'command exceeds the 64KB limit');
    }
    chunks.push(bulk);
  }

  return Buffer.concat(chunks);
}

module.exports = {
  encodeCommand,
  encodeBulk,
  byteLen,
  MAX_COMMAND_BYTES,
};
