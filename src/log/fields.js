'use strict';

/**
 * Build the structured log record for a read.
 * Metadata only: no secret field name or value is ever emitted
 * (lease.md 4.8).
 *
 * @param {{ref: string, tenant: string, mount: string, pathString: string}} parsed
 * @param {{outcome?: string, leaseId?: string, expiresAt?: number}} [meta]
 * @returns {object}
 */
function buildFields(parsed, meta = {}) {
  const record = {
    event: 'secret.read',
    ref: parsed.ref,
    tenant: parsed.tenant,
    mount: parsed.mount,
    path: parsed.pathString,
  };
  if (meta && meta.outcome) {
    record.outcome = meta.outcome;
  }
  if (meta && meta.leaseId) {
    record.leaseId = meta.leaseId;
  }
  if (meta && meta.expiresAt) {
    record.expiresAt = meta.expiresAt;
  }
  return record;
}

module.exports = {
  buildFields,
};
