'use strict';

const TENANT_CHARS = /^[a-z0-9-]+$/;
const MOUNT_CHARS = /^[a-z0-9-]+$/;
const MAX_SEGMENTS = 8;

function refError(message) {
  const err = new Error(message);
  err.code = 'InvalidRef';
  return err;
}

/**
 * Decode and validate a single path segment.
 *
 * @param {string} segment raw path segment
 * @returns {string} the decoded segment
 */
function normalizeSegment(segment) {
  if (typeof segment !== 'string') {
    throw refError('path segment must be a string');
  }
  let decoded;
  try {
    decoded = decodeURIComponent(segment);
  } catch (err) {
    throw refError('path segment has invalid percent-encoding');
  }
  if (decoded.length === 0) {
    throw refError('path segment must not be empty');
  }
  if (decoded === '.' || decoded === '..') {
    throw refError('path segment must not be a dot segment');
  }
  return decoded;
}

/**
 * Parse a vaultpin reference into its parts.
 *
 * @param {string} ref reference such as vaultpin://acme/apps/billing/db-password
 * @returns {{ref: string, tenant: string, mount: string, path: string[], pathString: string}}
 */
function parseRef(ref) {
  if (typeof ref !== 'string') {
    throw refError('reference must be a string');
  }
  const prefix = 'vaultpin://';
  if (!ref.startsWith(prefix)) {
    throw refError('reference must use the vaultpin scheme');
  }
  const rest = ref.slice(prefix.length);
  const parts = rest.split('/');
  if (parts.length < 2) {
    throw refError('reference must name a tenant and a mount');
  }
  const tenant = parts[0];
  const mount = parts[1];
  const path = parts.slice(2);
  return {
    ref,
    tenant,
    mount,
    path,
    pathString: path.join('/'),
  };
}

module.exports = {
  parseRef,
  normalizeSegment,
  TENANT_CHARS,
  MOUNT_CHARS,
  MAX_SEGMENTS,
};
