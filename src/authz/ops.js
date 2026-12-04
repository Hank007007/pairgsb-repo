'use strict';

/**
 * 角色强弱与操作所需的最低角色。
 *
 * 角色由弱到强：viewer < commenter < editor < owner。
 * 这张表是权限判定的公共口径，调用方只读使用。
 */

const ROLE_RANK = Object.freeze({
  viewer: 1,
  commenter: 2,
  editor: 3,
  owner: 4,
});

const ROLE_BY_RANK = Object.freeze({
  1: 'viewer',
  2: 'commenter',
  3: 'editor',
  4: 'owner',
});

const REQUIRED_ROLE = Object.freeze({
  view: 'viewer',
  comment: 'commenter',
  insert: 'editor',
  delete: 'editor',
  setAttr: 'editor',
  setRole: 'owner',
  removeRole: 'owner',
});

/**
 * 角色对应的强度值。未知角色视为 0。
 *
 * @param {string|null|undefined} role
 * @returns {number}
 */
function rankOf(role) {
  return ROLE_RANK[role] || 0;
}

/**
 * 强度值对应的角色名。未知强度返回 null。
 *
 * @param {number} rank
 * @returns {string|null}
 */
function roleForRank(rank) {
  return ROLE_BY_RANK[rank] || null;
}

/**
 * 某种操作要求的最低角色。未知操作返回 null。
 *
 * @param {string} type
 * @returns {string|null}
 */
function requiredRoleFor(type) {
  return REQUIRED_ROLE[type] || null;
}

/**
 * 判断 `role` 是否达到 `minimum`。
 *
 * @param {string|null|undefined} role
 * @param {string|null|undefined} minimum
 * @returns {boolean}
 */
function roleAtLeast(role, minimum) {
  const required = rankOf(minimum);
  if (required === 0) return false;
  return rankOf(role) >= required;
}

module.exports = {
  ROLE_RANK,
  REQUIRED_ROLE,
  rankOf,
  roleForRank,
  requiredRoleFor,
  roleAtLeast,
};
