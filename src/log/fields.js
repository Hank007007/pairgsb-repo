'use strict';

/**
 * Build the structured log record for a read.
 *
 * @param {{ref: string, tenant: string, mount: string, pathString: string}} parsed
 * @param {object} secret the secret payload returned by Vault
 * @returns {object}
 */
function buildFields(parsed, secret) {
  return {
    event: 'secret.read',
    ref: parsed.ref,
    tenant: parsed.tenant,
    mount: parsed.mount,
    path: parsed.pathString,
    detail: JSON.stringify(secret),
  };
}

module.exports = {
  buildFields,
};
