'use strict';

const { parseRef } = require('./ref/parse');
const { authorize } = require('./access/authorize');
const { LeaseCache } = require('./cache/leases');
const { shouldRenew, applyRenewal } = require('./lease/renew');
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
 * Pipeline (design.md): parse, normalize, authorize, cache lookup,
 * fetch or renew, project fields, log. Authorization runs on every
 * read, cache hit or not.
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

  authorize(identity, parsed);

  const cached = cache.get(parsed);
  if (cached) {
    if (cached.dynamic && shouldRenew(cached, cache.clock())) {
      const response = await client.renew(cached.leaseId);
      applyRenewal(cached, response, cache.clock());
    }
    logger.info(
      buildFields(parsed, {
        outcome: 'served',
        leaseId: cached.leaseId,
        expiresAt: cached.expiresAt,
      }),
    );
    return pickFields(cached.value, options.fields);
  }

  const stale = cache.peek(parsed);
  if (stale && stale.dynamic && shouldRenew(stale, cache.clock())) {
    const response = await client.renew(stale.leaseId);
    applyRenewal(stale, response, cache.clock());
    logger.info(
      buildFields(parsed, {
        outcome: 'renewed',
        leaseId: stale.leaseId,
        expiresAt: stale.expiresAt,
      }),
    );
    return pickFields(stale.value, options.fields);
  }

  try {
    const response = await client.read(parsed);
    const entry = cache.put(parsed, {
      value: response.value,
      leaseId: response.leaseId,
      leaseDuration: response.leaseDuration,
      dynamic: response.dynamic,
    });
    logger.info(
      buildFields(parsed, {
        outcome: 'served',
        leaseId: entry.leaseId,
        expiresAt: entry.expiresAt,
      }),
    );
    return pickFields(entry.value, options.fields);
  } catch (err) {
    if (
      stale &&
      !stale.dynamic &&
      !stale.staleSpent &&
      cache.clock() < stale.expiresAt
    ) {
      stale.staleSpent = true;
      logger.info(
        buildFields(parsed, {
          outcome: 'served',
          leaseId: stale.leaseId,
          expiresAt: stale.expiresAt,
        }),
      );
      return pickFields(stale.value, options.fields);
    }
    logger.info(buildFields(parsed, { outcome: 'failed' }));
    throw err;
  }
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
