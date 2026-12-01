'use strict';

const { GatewayError } = require('../errors');
const { decodeReply } = require('../wire/decode');
const { encodeCommand } = require('../wire/encode');
const { buildOp } = require('../ops/build');
const { adaptReply, findError, mapErrorCode } = require('../ops/reply');

const MAX_BODY_BYTES = 256 * 1024;
const MAX_COMMANDS = 32;

async function readBody(body) {
  if (body === undefined || body === null) {
    return Buffer.alloc(0);
  }
  if (typeof body === 'string') {
    if (Buffer.byteLength(body, 'utf8') > MAX_BODY_BYTES) {
      throw new GatewayError('REQUEST_TOO_LARGE', 413);
    }
    return Buffer.from(body, 'utf8');
  }
  if (Buffer.isBuffer(body)) {
    if (body.length > MAX_BODY_BYTES) {
      throw new GatewayError('REQUEST_TOO_LARGE', 413);
    }
    return body;
  }
  if (typeof body[Symbol.asyncIterator] === 'function') {
    const chunks = [];
    let total = 0;
    let tooLarge = false;

    for await (const chunk of body) {
      const bytes = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk);
      total += bytes.length;
      if (total > MAX_BODY_BYTES) {
        tooLarge = true;
        break;
      }
      chunks.push(bytes);
    }

    if (tooLarge) {
      throw new GatewayError('REQUEST_TOO_LARGE', 413);
    }
    return Buffer.concat(chunks, total);
  }
  return Buffer.from(JSON.stringify(body), 'utf8');
}

function failure(status, code, index) {
  const error = { code };
  if (Number.isInteger(index)) {
    error.index = index;
  }
  return { status, body: { ok: false, error } };
}

async function handle(req, upstream) {
  const request = req || {};

  let raw;
  try {
    raw = await readBody(request.body);
  } catch (err) {
    if (err instanceof GatewayError) {
      return failure(err.status, err.code);
    }
    return failure(500, 'INTERNAL_ERROR');
  }

  let payload;
  try {
    payload = JSON.parse(raw.toString('utf8'));
  } catch (err) {
    return failure(400, 'BAD_REQUEST');
  }

  const isBatch = Array.isArray(payload);
  const commands = isBatch ? payload : [payload];
  if (commands.length > MAX_COMMANDS) {
    return failure(400, 'TOO_MANY_COMMANDS');
  }
  if (commands.length === 0) {
    return { status: 200, body: { ok: true, data: [] } };
  }

  let wire;
  try {
    wire = Buffer.concat(
      commands.map((command) => encodeCommand(buildOp(command, request.tenant))),
    );
  } catch (err) {
    if (err instanceof GatewayError) {
      return failure(err.status, err.code);
    }
    return failure(500, 'INTERNAL_ERROR');
  }

  let replyBytes;
  try {
    replyBytes = await upstream.send(wire);
  } catch (err) {
    return failure(502, 'UPSTREAM_ERROR');
  }

  let decoded;
  try {
    decoded = decodeReply(
      Buffer.isBuffer(replyBytes) ? replyBytes : Buffer.from(String(replyBytes), 'utf8'),
    );
  } catch (err) {
    return failure(200, 'UPSTREAM_ERROR', 0);
  }

  if (decoded.length !== commands.length) {
    const index = Math.min(decoded.length, commands.length - 1);
    return failure(200, 'UPSTREAM_ERROR', index);
  }

  const data = [];

  for (let index = 0; index < commands.length; index += 1) {
    const command = commands[index] || {};
    const reply = decoded[index];
    if (reply === null || reply === undefined) {
      return failure(200, 'UPSTREAM_ERROR', index);
    }

    const errorReply = findError(reply);
    if (errorReply !== null) {
      return failure(200, mapErrorCode(errorReply.value), index);
    }

    if (
      command.op === 'mget'
      && (reply.type !== 'array'
        || !Array.isArray(command.keys)
        || reply.value.length !== command.keys.length)
    ) {
      return failure(200, 'UPSTREAM_ERROR', index);
    }

    try {
      data.push(adaptReply(reply, command.op));
    } catch (err) {
      return failure(200, 'UPSTREAM_ERROR', index);
    }
  }

  return {
    status: 200,
    body: { ok: true, data: isBatch ? data : data[0] },
  };
}

module.exports = {
  handle,
  MAX_BODY_BYTES,
  MAX_COMMANDS,
};
