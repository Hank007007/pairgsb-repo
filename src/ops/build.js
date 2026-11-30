'use strict';

const { scopeKey } = require('../keys/scope');

function buildOp(command, tenant) {
  const cmd = command || {};
  const op = cmd.op;

  switch (op) {
    case 'get':
      return ['GET', scopeKey(cmd.key, tenant)];

    case 'mget':
      return ['MGET', ...cmd.keys];

    case 'set': {
      const args = ['SET', scopeKey(cmd.key, tenant), String(cmd.value)];
      if (cmd.ttl !== undefined) {
        args.push('EX', String(cmd.ttl));
      }
      return args;
    }

    case 'del':
      return ['DEL', ...cmd.keys];

    case 'scan': {
      const args = ['SCAN', '0', 'MATCH', cmd.match];
      if (cmd.count !== undefined) {
        args.push('COUNT', String(cmd.count));
      }
      return args;
    }

    default:
      throw new Error(`unsupported op: ${String(op)}`);
  }
}

module.exports = {
  buildOp,
};
