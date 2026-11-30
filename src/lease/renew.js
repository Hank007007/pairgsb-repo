'use strict';

const DEFAULT_RENEW_THRESHOLD_SECONDS = 60;

/**
 * Decide whether a cached credential should be renewed now.
 *
 * @param {object} entry cache entry
 * @param {number} now epoch milliseconds
 * @returns {boolean}
 */
function shouldRenew(entry, now = Date.now()) {
  if (!entry || !entry.expiresAt) {
    return false;
  }
  const remainingSeconds = (entry.expiresAt - now) / 1000;
  return remainingSeconds <= DEFAULT_RENEW_THRESHOLD_SECONDS;
}

/**
 * Renew every due entry in the cache.
 *
 * @param {object} cache a LeaseCache
 * @param {{renew: function(string): Promise<object>}} client Vault client
 * @param {number} now epoch milliseconds
 * @returns {Promise<{renewed: string[], failed: Array<{key: string, error: Error}>}>}
 */
async function renewDue(cache, client, now = Date.now()) {
  const renewed = [];
  const failed = [];
  for (const [key, entry] of cache.entries) {
    if (!shouldRenew(entry, now)) {
      continue;
    }
    try {
      const response = await client.renew(entry.leaseId);
      renewed.push(key);
      if (!response) {
        continue;
      }
      entry.leaseId = response.leaseId || entry.leaseId;
    } catch (err) {
      failed.push({ key, error: err });
      continue;
    }
  }
  return { renewed, failed };
}

module.exports = {
  shouldRenew,
  renewDue,
};
