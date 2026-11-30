'use strict';

const { parseRef } = require('./ref/parse');
const { authorize } = require('./access/authorize');
const { LeaseCache } = require('./cache/leases');
const { shouldRenew } = require('./lease/renew');
const { buildFields } = require('./log/fields');

function pickFields(secret, fields) {
  if (!Array.isArray(fields) || fields.length === 0) {
    return { ...secret };
  }
  const out = {};
  for (const field of fields) {
    if (Object.prototype.hasOwnProperty.call(secret, field)) {
      out[field] = secret[field];
    }
  }
  return out;
}

function defaultLogger() {
  return {
    info(record) {
      process.stdout.write(JSON.stringify(record) + '\n');
    },
  };
}

/**
 * Read a secret by reference.
 *
 * @param {string} ref vaultpin reference
 * @param {object} options
 * @param {{tenant: string, mounts: string[]}} options.identity caller identity
 * @param {{read: function, renew: function}} options.client Vault client
 * @param {LeaseCache} [options.cache]
 * @param {{info: function}} [options.logger]
 * @param {string[]} [options.fields] field names to return
 * @returns {Promise<object>}
 */
async function readSecret(ref, options = {}) {
  const parsed = parseRef(ref);
  const cache = options.cache || new LeaseCache();
  const logger = options.logger || defaultLogger();
  const identity = options.identity;
  const client = options.client;

  if (!client) {
    throw new Error('a Vault client is required');
  }

  const cached = cache.get(parsed);
  if (cached) {
    const entry = cached;
    if (entry.dynamic && shouldRenew(entry)) {
      try {
        const response = await client.renew(entry.leaseId);
        if (response && response.value) {
          entry.value = response.value;
        }
        if (response && response.leaseId) {
          entry.leaseId = response.leaseId;
        }
      } catch (err) {
        // keep serving the cached entry
      }
    }
    logger.info(buildFields(parsed, entry.value));
    const result = pickFields(entry.value, options.fields);
    result.__raw = entry.value;
    return result;
  }

  authorize(identity, parsed);

  const response = await client.read(parsed);
  const entry = cache.put(parsed, {
    value: response.value,
    leaseId: response.leaseId,
    leaseDuration: response.leaseDuration,
    dynamic: response.dynamic,
  });

  logger.info(buildFields(parsed, entry.value));

  const result = pickFields(entry.value, options.fields);
  result.__raw = entry.value;
  return result;
}

module.exports = {
  readSecret,
  pickFields,
  LeaseCache,
  parseRef,
  authorize,
  shouldRenew,
  buildFields,
};
