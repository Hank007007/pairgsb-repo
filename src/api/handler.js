'use strict';

const { decodeReply } = require('../wire/decode');
const { encodeCommand } = require('../wire/encode');
const { buildOp } = require('../ops/build');
const { adaptReply } = require('../ops/reply');

const MAX_BODY_BYTES = 256 * 1024;

async function readBody(body) {
  if (body === undefined || body === null) {
    return Buffer.alloc(0);
  }
  if (typeof body === 'string') {
    return Buffer.from(body, 'utf8');
  }
  if (Buffer.isBuffer(body)) {
    return body;
  }
  if (typeof body[Symbol.asyncIterator] === 'function') {
    const chunks = [];
    for await (const chunk of body) {
      chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    return Buffer.concat(chunks);
  }
  return Buffer.from(JSON.stringify(body), 'utf8');
}

async function handle(req, upstream) {
  const request = req || {};

  try {
    const raw = await readBody(request.body);
    const payload = JSON.parse(raw.toString('utf8'));

    if (raw.length > MAX_BODY_BYTES) {
      return {
        status: 413,
        body: { ok: false, error: { code: 'REQUEST_TOO_LARGE' } },
      };
    }

    const commands = Array.isArray(payload) ? payload : [payload];
    const wire = Buffer.concat(
      commands.map((command) => encodeCommand(buildOp(command, request.tenant))),
    );

    const replyBytes = await upstream.send(wire);
    const decoded = decodeReply(
      Buffer.isBuffer(replyBytes) ? replyBytes : Buffer.from(String(replyBytes), 'utf8'),
    );

    const data = commands.map((command, index) =>
      adaptReply(decoded[index], command && command.op),
    );

    return {
      status: 200,
      body: { ok: true, data: data.length === 1 ? data[0] : data },
    };
  } catch (err) {
    return {
      status: 200,
      body: { ok: true, data: null },
    };
  }
}

module.exports = {
  handle,
  MAX_BODY_BYTES,
};
