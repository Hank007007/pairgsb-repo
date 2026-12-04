'use strict';

const { isUnder } = require('./path');
const { ROLE_RANK, roleForRank } = require('./ops');

/**
 * 读取操作者在文档上的成员角色。
 *
 * @param {object} grants
 * @param {string} actor
 * @returns {string|null}
 */
function memberRoleFor(grants, actor) {
  if (!grants || !grants.members) return null;
  return grants.members[actor] || null;
}

/**
 * 收集命中当前节点的分享授权。
 *
 * @param {object} grants
 * @param {string} actor
 * @param {string} docId
 * @param {string} path
 * @returns {object[]}
 */
function sharesFor(grants, actor, docId, path) {
  const shares = Array.isArray(grants && grants.shares) ? grants.shares : [];
  return shares.filter((share) => {
    if (!share) return false;
    if (share.grantee !== actor) return false;
    if (share.docId !== docId) return false;
    return isUnder(share.path, path);
  });
}

/**
 * 收集该操作者在该文档上的撤销条目所指向的子树。
 *
 * @param {object} grants
 * @param {string} actor
 * @param {string} docId
 * @returns {string[]}
 */
function revokedPathsFor(grants, actor, docId) {
  const revocations = Array.isArray(grants && grants.revocations) ? grants.revocations : [];
  return revocations
    .filter((entry) => entry && entry.actor === actor && entry.docId === docId)
    .map((entry) => entry.path);
}

/**
 * 合成操作者在目标节点上的角色。
 *
 * @param {object} grants 授权快照
 * @param {string} actor 操作者
 * @param {string} docId 文档 id
 * @param {string} path 目标节点路径
 * @param {number} now 当前毫秒时间戳
 * @returns {{role: string|null}}
 */
function resolveRole(grants, actor, docId, path, now) {
  let role = memberRoleFor(grants, actor);
  const shares = sharesFor(grants, actor, docId, path);

  for (const share of shares) {
    if (share.expiresAt == now) continue;
    if (role == null) {
      role = share.role;
    } else {
      role = roleForRank(Math.max(ROLE_RANK[role] || 0, ROLE_RANK[share.role] || 0));
    }
  }

  const revokedPaths = revokedPathsFor(grants, actor, docId);

  return { role };
}

/**
 * 构造一份授权快照。
 *
 * @param {object} [init]
 * @param {object} [init.members]
 * @param {object[]} [init.shares]
 * @param {object[]} [init.revocations]
 * @param {number} [init.version]
 * @returns {object}
 */
function createGrants(init) {
  const source = init || {};
  return {
    members: Object.assign({}, source.members),
    shares: Array.isArray(source.shares) ? source.shares.slice() : [],
    revocations: Array.isArray(source.revocations) ? source.revocations.slice() : [],
    version: typeof source.version === 'number' ? source.version : 1,
  };
}

/**
 * 递增授权快照版本。
 *
 * @param {object} grants
 * @returns {object}
 */
function bumpVersion(grants) {
  grants.version = (grants.version || 0) + 1;
  return grants;
}

/**
 * 登记一条分享授权并递增版本。
 *
 * @param {object} grants
 * @param {{docId: string, grantee: string, role: string, path: string, expiresAt: number}} share
 * @returns {object}
 */
function addShare(grants, share) {
  grants.shares.push(share);
  return bumpVersion(grants);
}

/**
 * 登记一条撤销条目并递增版本。
 *
 * @param {object} grants
 * @param {{docId: string, actor: string, path: string}} entry
 * @returns {object}
 */
function addRevocation(grants, entry) {
  grants.revocations.push(entry);
  return bumpVersion(grants);
}

/**
 * 设置成员角色并递增版本。传 null 表示移除成员。
 *
 * @param {object} grants
 * @param {string} actor
 * @param {string|null} role
 * @returns {object}
 */
function setMember(grants, actor, role) {
  if (role == null) {
    delete grants.members[actor];
  } else {
    grants.members[actor] = role;
  }
  return bumpVersion(grants);
}

module.exports = {
  resolveRole,
  memberRoleFor,
  sharesFor,
  revokedPathsFor,
  createGrants,
  bumpVersion,
  addShare,
  addRevocation,
  setMember,
};
