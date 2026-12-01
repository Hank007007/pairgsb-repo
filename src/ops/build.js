'use strict';

const { GatewayError } = require('../errors');
const { scopeKey, scopePattern } = require('../keys/scope');

function badArgument(message) {
  return new GatewayError('BAD_ARGUMENT', 400, message);
}

function scopeKeys(keys, tenant) {
  if (!Array.isArray(keys) || keys.length === 0) {
    throw badArgument('keys must be a non-empty array');
  }
  return keys.map((key) => scopeKey(key, tenant));
}

function positiveInteger(value, name) {
  if (typeof value === 'number') {
    if (!Number.isSafeInteger(value) || value <= 0) {
      throw badArgument(`${name} must be a positive integer`);
    }
    return String(value);
  }

  if (typeof value === 'string' && /^\d+$/.test(value)) {
    const parsed = Number(value);
    if (!Number.isSafeInteger(parsed) || parsed <= 0) {
      throw badArgument(`${name} must be a positive integer`);
    }
    return String(parsed);
  }

  throw badArgument(`${name} must be a positive integer`);
}

function buildOp(command, tenant) {
  const cmd = command || {};
  const op = cmd.op;

  switch (op) {
    case 'get':
      return ['GET', scopeKey(cmd.key, tenant)];

    case 'mget':
      return ['MGET', ...scopeKeys(cmd.keys, tenant)];

    case 'set': {
      const args = ['SET', scopeKey(cmd.key, tenant), String(cmd.value)];
      if (cmd.ttl !== undefined) {
        args.push('EX', positiveInteger(cmd.ttl, 'ttl'));
      }
      return args;
    }

    case 'del':
      return ['DEL', ...scopeKeys(cmd.keys, tenant)];

    case 'scan': {
      const args = ['SCAN', '0', 'MATCH', scopePattern(cmd.match, tenant)];
      if (cmd.count !== undefined) {
        args.push('COUNT', positiveInteger(cmd.count, 'count'));
      }
      return args;
    }

    default:
      throw new GatewayError('UNSUPPORTED_OP', 400, `unsupported op: ${String(op)}`);
  }
}

module.exports = {
  buildOp,
};
