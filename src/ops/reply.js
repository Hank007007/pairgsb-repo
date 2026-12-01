'use strict';

function toJson(node) {
  if (node === null || node === undefined) {
    return null;
  }
  if (Array.isArray(node)) {
    return node.map(toJson);
  }
  if (node.type === 'array') {
    return node.value.map(toJson);
  }
  if (node.type === 'null') {
    return null;
  }
  if (node.type === 'error') {
    throw new Error('cannot convert an error reply to a value');
  }
  return node.value;
}

function findError(node) {
  if (node === null || node === undefined) {
    return null;
  }
  if (node.type === 'error') {
    return node;
  }
  if (node.type === 'array') {
    for (const item of node.value) {
      const found = findError(item);
      if (found) {
        return found;
      }
    }
  }
  return null;
}

function mapErrorCode(message) {
  const text = String(message || '').replace(/^-/, '');
  const prefix = text.split(/\s+/, 1)[0];
  if (prefix === 'WRONGTYPE') {
    return 'WRONG_TYPE';
  }
  if (prefix === 'NOAUTH') {
    return 'UPSTREAM_AUTH';
  }
  return 'UPSTREAM_ERROR';
}

function adaptReply(reply, op) {
  if (reply === null || reply === undefined) {
    return null;
  }

  if (op === 'scan') {
    if (reply.type !== 'array' || reply.value.length !== 2) {
      throw new Error('unexpected scan reply shape');
    }
    const cursor = reply.value[0];
    const keys = reply.value[1];
    if (cursor.type === 'array' || keys.type !== 'array') {
      throw new Error('unexpected scan reply shape');
    }
    return {
      cursor: toJson(cursor),
      keys: keys.value.map(toJson),
    };
  }

  if (op === 'mget') {
    if (reply.type !== 'array') {
      throw new Error('unexpected mget reply shape');
    }
    return reply.value.map(toJson);
  }

  if (op === 'del') {
    if (reply.type !== 'integer') {
      throw new Error('unexpected del reply shape');
    }
    return reply.value;
  }

  return toJson(reply);
}

module.exports = {
  adaptReply,
  findError,
  mapErrorCode,
};
