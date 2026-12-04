'use strict';

/**
 * 审计日志。
 *
 * 每条记录描述一次授权判定或一个批次的处理结果。日志保存在内存中，
 * 按写入顺序返回副本；生产环境可以替换为持久化实现，接口保持不变。
 */
class AuditLog {
  constructor() {
    this.records = [];
  }

  /**
   * 写入一条审计记录。返回写入内容的副本。
   *
   * @param {object} entry
   * @returns {object}
   */
  record(entry) {
    const stored = Object.assign({ at: Date.now() }, entry);
    this.records.push(stored);
    return Object.assign({}, stored);
  }

  /**
   * 返回全部记录（副本）。
   *
   * @returns {object[]}
   */
  entries() {
    return this.records.map((entry) => Object.assign({}, entry));
  }

  /**
   * 按文档筛选记录（副本）。
   *
   * @param {string} docId
   * @returns {object[]}
   */
  forDoc(docId) {
    return this.entries().filter((entry) => entry.docId === docId);
  }

  /**
   * 清空审计日志。
   */
  clear() {
    this.records.length = 0;
  }
}

module.exports = {
  AuditLog,
};
