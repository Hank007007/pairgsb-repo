'use strict';

const IDENT_CHARS = /^[a-z0-9-]+$/;
const MAX_SEGMENTS = 8;

function refError(message) {
  const err = new Error(message);
  err.code = 'InvalidRef';
  return err;
}

/**
 * Decode a percent-escaped segment, then re-apply every rule to the
 * decoded text (ref-format.md 2.3).
 *
 * @param {string} segment raw segment
 * @param {string} kind label for error messages
 * @returns {string} the decoded segment
 */
function decodeSegment(segment, kind) {
  let decoded;
  try {
    decoded = decodeURIComponent(segment);
  } catch (err) {
    throw refError(kind + ' has invalid percent-encoding');
  }
  return decoded;
}

/**
 * Validate a tenant or mount identifier. The literal form must match
 * [a-z0-9-]+; the decoded form is checked again (ref-format.md 2.1, 2.3).
 *
 * @param {string} segment raw identifier
 * @param {string} kind 'tenant' or 'mount'
 * @returns {string} the validated identifier
 */
function normalizeIdentifier(segment, kind) {
  if (typeof segment !== 'string' || !IDENT_CHARS.test(segment)) {
    throw refError(kind + ' must match [a-z0-9-]+');
  }
  const decoded = decodeSegment(segment, kind);
  if (!IDENT_CHARS.test(decoded)) {
    throw refError(kind + ' must match [a-z0-9-]+');
  }
  return decoded;
}

/**
 * Decode and validate a single path segment. The literal form and the
 * decoded form must both satisfy the segment rules (ref-format.md 2.3).
 *
 * @param {string} segment raw path segment
 * @returns {string} the decoded segment
 */
function normalizeSegment(segment) {
  if (typeof segment !== 'string') {
    throw refError('path segment must be a string');
  }
  if (segment.length === 0) {
    throw refError('path segment must not be empty');
  }
  if (segment === '.' || segment === '..') {
    throw refError('path segment must not be a dot segment');
  }
  const decoded = decodeSegment(segment, 'path segment');
  if (decoded.length === 0) {
    throw refError('path segment must not be empty');
  }
  if (decoded === '.' || decoded === '..') {
    throw refError('path segment must not be a dot segment');
  }
  if (decoded.indexOf('/') !== -1) {
    throw refError('path segment must not contain a separator');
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
  if (parts.length < 3) {
    throw refError('reference must name a tenant, a mount, and a path');
  }
  const tenant = normalizeIdentifier(parts[0], 'tenant');
  const mount = normalizeIdentifier(parts[1], 'mount');
  const path = parts.slice(2).map(normalizeSegment);
  if (path.length > MAX_SEGMENTS) {
    throw refError('reference has more than ' + MAX_SEGMENTS + ' path segments');
  }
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
  IDENT_CHARS,
  MAX_SEGMENTS,
};
