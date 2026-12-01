'use strict';

function accessDenied() {
  const err = new Error('access denied');
  err.code = 'AccessDenied';
  return err;
}

/**
 * Segment-wise match of a pattern against a target (access.md 3.3).
 * `*` consumes exactly one non-empty segment, `**` consumes one or more,
 * any other segment is a literal. Both sides must be fully consumed.
 *
 * @param {string[]} patternSegs
 * @param {string[]} targetSegs
 * @returns {boolean}
 */
function matchSegments(patternSegs, targetSegs) {
  if (patternSegs.length === 0) {
    return targetSegs.length === 0;
  }
  const [head, ...rest] = patternSegs;
  if (head === '**') {
    for (let count = 1; count <= targetSegs.length; count += 1) {
      if (matchSegments(rest, targetSegs.slice(count))) {
        return true;
      }
    }
    return false;
  }
  if (targetSegs.length === 0) {
    return false;
  }
  if (head === '*') {
    return targetSegs[0].length > 0 && matchSegments(rest, targetSegs.slice(1));
  }
  return head === targetSegs[0] && matchSegments(rest, targetSegs.slice(1));
}

/**
 * Decide whether a granted mount pattern covers a target mount path.
 * Patterns are anchored: a literal matches only the identical segment
 * sequence and nothing is an implicit prefix.
 *
 * @param {string} granted pattern from the caller's grant list
 * @param {string} mount   mount (optionally with path) from the reference
 * @returns {boolean}
 */
function mountMatch(granted, mount) {
  if (typeof granted !== 'string' || typeof mount !== 'string') {
    return false;
  }
  return matchSegments(granted.split('/'), mount.split('/'));
}

/**
 * Authorize a parsed reference against a caller identity.
 * Denials are uniform: the same code and message whether the tenant
 * mismatched, the mount was not granted, or both (access.md 3.5).
 *
 * @param {{tenant: string, mounts: string[]}} identity
 * @param {{tenant: string, mount: string, pathString: string}} parsed
 * @returns {true}
 */
function authorize(identity, parsed) {
  if (!identity || typeof identity !== 'object') {
    throw accessDenied();
  }
  const tenantOk = identity.tenant === parsed.tenant;
  const target = parsed.pathString
    ? parsed.mount + '/' + parsed.pathString
    : parsed.mount;
  const mounts = Array.isArray(identity.mounts) ? identity.mounts : [];
  const mountOk = mounts.some((pattern) => mountMatch(pattern, target));
  if (!tenantOk || !mountOk) {
    throw accessDenied();
  }
  return true;
}

module.exports = {
  authorize,
  mountMatch,
};
