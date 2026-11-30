'use strict';

const fs = require('node:fs');
const path = require('node:path');

/**
 * Load the fake Vault responses shipped under fixtures/.
 *
 * @returns {Record<string, {value: object, leaseId: string, leaseDuration: number, dynamic?: boolean}>}
 */
function loadResponses() {
  const file = path.join(__dirname, 'vault.json');
  const raw = JSON.parse(fs.readFileSync(file, 'utf8'));
  return raw.responses;
}

/**
 * Build a fake Vault client from an in-memory response map.
 *
 * The client mirrors the surface the real transport exposes: `read(parsed)`
 * returns the response shape Vault gives for a secret read, and
 * `renew(leaseId)` returns a fresh lease for that id.
 *
 * @param {Record<string, object>} [responses]
 * @returns {{read: function, renew: function, reads: string[], renewals: string[]}}
 */
function createFakeClient(responses) {
  const table = responses || {};
  const byLease = new Map();
  for (const response of Object.values(table)) {
    if (response && response.leaseId) {
      byLease.set(response.leaseId, response);
    }
  }

  const reads = [];
  const renewals = [];
  let renewalCounter = 0;

  return {
    reads,
    renewals,

    async read(parsed) {
      reads.push(parsed.ref);
      const response = table[parsed.ref];
      if (!response) {
        const err = new Error('secret not found');
        err.code = 'NotFound';
        throw err;
      }
      return {
        value: { ...response.value },
        leaseId: response.leaseId,
        leaseDuration: response.leaseDuration,
        dynamic: Boolean(response.dynamic),
      };
    },

    async renew(leaseId) {
      renewals.push(leaseId);
      const template = byLease.get(leaseId);
      if (!template) {
        const err = new Error('lease not found');
        err.code = 'LeaseNotFound';
        throw err;
      }
      renewalCounter += 1;
      const next = 'lease-' + renewalCounter;
      byLease.set(next, template);
      return {
        leaseId: next,
        leaseDuration: template.leaseDuration,
      };
    },
  };
}

module.exports = {
  loadResponses,
  createFakeClient,
};
