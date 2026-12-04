'use strict';

/**
 * 授权判定的结论缓存。
 *
 * 缓存保存的是「某个操作者在某份文档上一次判定」的结论，供短时间内重复
 * 判定复用。缓存对象的生命周期由调用方掌握；授权快照更新后可以整体丢弃。
 */
class DecisionCache {
  constructor() {
    this.entries = new Map();
  }

  /**
   * 生成缓存键。
   *
   * @param {string} actor
   * @param {string} docId
   * @returns {string}
   */
  key(actor, docId) {
    return `${actor}::${docId}`;
  }

  /**
   * 读取缓存中的结论，未命中返回 null。
   *
   * @param {string} actor
   * @param {string} docId
   * @returns {object|null}
   */
  get(actor, docId) {
    const key = this.key(actor, docId);
    const hit = this.entries.get(key);
    return hit ? hit : null;
  }

  /**
   * 写入一条结论。
   *
   * @param {string} actor
   * @param {string} docId
   * @param {object} decision
   * @returns {object} 写入的结论
   */
  set(actor, docId, decision) {
    this.entries.set(this.key(actor, docId), decision);
    return decision;
  }

  /**
   * 清空缓存。
   */
  clear() {
    this.entries.clear();
  }

  /**
   * 当前缓存条目数。
   *
   * @returns {number}
   */
  get size() {
    return this.entries.size;
  }
}

module.exports = {
  DecisionCache,
};
