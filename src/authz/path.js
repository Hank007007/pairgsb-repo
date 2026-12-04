'use strict';

/**
 * 节点路径工具。
 *
 * 文档树路径形如 `body/2/section/14/paragraph/3`，相邻段用一个 `/` 分隔。
 * 客户端送来的路径按原样保存，判定时再参与比较。
 */

/**
 * 归一化一个路径字符串：去掉首尾的 `/`，并去掉首尾空白。
 *
 * @param {string} path
 * @returns {string}
 */
function normalizePath(path) {
  if (typeof path !== 'string') return '';
  return path.trim().replace(/^\/+/, '').replace(/\/+$/, '');
}

/**
 * 把路径拆成段。空段会被丢弃。
 *
 * @param {string} path
 * @returns {string[]}
 */
function segments(path) {
  const normalized = normalizePath(path);
  if (normalized === '') return [];
  return normalized.split('/').filter((segment) => segment !== '');
}

/**
 * 判断 `nodePath` 是否位于 `ancestorPath` 所标识的子树内。
 * 节点自身算作位于自己的子树内。
 *
 * @param {string} ancestorPath
 * @param {string} nodePath
 * @returns {boolean}
 */
function isUnder(ancestorPath, nodePath) {
  const ancestor = normalizePath(ancestorPath);
  const node = normalizePath(nodePath);
  if (ancestor === '') return true;
  return node.startsWith(ancestor);
}

module.exports = {
  normalizePath,
  segments,
  isUnder,
};
