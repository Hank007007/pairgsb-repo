'use strict';

function escapeLiteral(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function deny(code, message) {
  const err = new Error(message);
  err.code = code;
  return err;
}

/**
 * Decide whether a granted mount pattern covers a target mount path.
 *
 * @param {string} granted pattern from the caller's grant list
 * @param {string} mount   mount (optionally with path) from the reference
 * @returns {boolean}
 */
function mountMatch(granted, mount) {
  if (typeof granted !== 'string' || typeof mount !== 'string') {
    return false;
  }
  const source = escapeLiteral(granted)
    .replace(/\\\*\\\*/g, '.*')
    .replace(/\\\*/g, '[^/]*');
  const pattern = new RegExp('^' + source);
  return pattern.test(mount);
}

/**
 * Authorize a parsed reference against a caller identity.
 *
 * @param {{tenant: string, mounts: string[]}} identity
 * @param {{tenant: string, mount: string, pathString: string}} parsed
 * @returns {true}
 */
function authorize(identity, parsed) {
  if (!identity || typeof identity !== 'object') {
    throw deny('no identity', 'caller identity is required');
  }
  const target = parsed.pathString
    ? parsed.mount + '/' + parsed.pathString
    : parsed.mount;
  const mounts = Array.isArray(identity.mounts) ? identity.mounts : [];
  const granted = mounts.some((pattern) => mountMatch(pattern, target));
  if (!granted) {
    if (identity.tenant !== parsed.tenant) {
      throw deny('tenant mismatch', 'tenant mismatch');
    }
    throw deny('mount not granted', 'mount not granted');
  }
  return true;
}

module.exports = {
  authorize,
  mountMatch,
};
