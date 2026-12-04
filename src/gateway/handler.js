'use strict';

const { resolveRole } = require('../authz/grants');
const { requiredRoleFor, roleAtLeast } = require('../authz/ops');
const { DecisionCache } = require('./cache');

/**
 * 操作网关。
 *
 * 负责接收单条或批量操作，做授权判定，把允许的操作收进变更日志，
 * 把每一条判定和每个批次的结果写进审计日志。
 */
class Gateway {
  /**
   * @param {object} options
   * @param {object} options.grants 授权快照
   * @param {object} options.audit 审计日志（需实现 record）
   * @param {object} [options.cache] 判定缓存
   * @param {() => number} [options.now] 当前毫秒时间戳
   */
  constructor(options) {
    const opts = options || {};
    this.grants = opts.grants;
    this.audit = opts.audit;
    this.cache = opts.cache || new DecisionCache();
    this.now = typeof opts.now === 'function' ? opts.now : () => Date.now();
    this.changeLog = [];
  }

  /**
   * 授权判定的核心：给定操作者、文档、操作类型和目标节点，返回结论。
   *
   * @param {string} actor
   * @param {string} docId
   * @param {string} type
   * @param {string} path
   * @returns {{allowed: boolean, role: string|null, requiredRole: string|null, path: string, type: string}}
   */
  decide(actor, docId, type, path) {
    const cached = this.cache.get(actor, docId);
    if (cached) return cached;

    const { role } = resolveRole(this.grants, actor, docId, path, this.now());
    const requiredRole = requiredRoleFor(type);
    const decision = {
      allowed: roleAtLeast(role, requiredRole),
      role,
      requiredRole,
      path,
      type,
    };

    this.cache.set(actor, docId, decision);
    return decision;
  }

  /**
   * 处理一条操作。
   *
   * @param {object} op
   * @returns {{accepted: boolean, reason: string, decision: object}}
   */
  handleOp(op) {
    const actor = op.actor;
    const docId = op.docId;
    const targetPath = op.type === 'setAttr' ? op.parentPath : op.path;

    const decision = this.decide(actor, docId, op.type, targetPath);

    this.audit.record({
      kind: 'op',
      docId,
      actor,
      type: op.type,
      path: targetPath,
      allowed: decision.allowed,
      role: decision.role,
      requiredRole: decision.requiredRole,
      opId: op.opId,
    });

    if (!decision.allowed) {
      return { accepted: false, reason: 'forbidden', decision };
    }

    this.changeLog.push(op);
    return { accepted: true, reason: 'ok', decision };
  }

  /**
   * 处理一个批次。批次内任意一条被拒，整个批次都不生效。
   *
   * @param {object[]} ops
   * @returns {{accepted: boolean, acceptedOps: object[], rejected: object[]}}
   */
  handleBatch(ops) {
    const batchId = `batch-${this.changeLog.length + 1}`;
    const acceptedOps = [];
    const rejected = [];

    for (const op of ops) {
      const outcome = this.handleOp(op);
      if (outcome.accepted) {
        acceptedOps.push(op);
      } else {
        rejected.push({ opId: op.opId, reason: outcome.reason });
      }
    }

    const accepted = rejected.length === 0;

    this.audit.record({
      kind: 'batch',
      batchId,
      docId: ops.length > 0 ? ops[0].docId : null,
      size: ops.length,
      accepted,
      acceptedCount: acceptedOps.length,
      rejectedCount: rejected.length,
    });

    return { accepted, acceptedOps, rejected };
  }
}

/**
 * 创建一个网关。
 *
 * @param {object} options
 * @returns {Gateway}
 */
function createGateway(options) {
  return new Gateway(options);
}

module.exports = {
  Gateway,
  createGateway,
};
