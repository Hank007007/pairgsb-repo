'use strict';

const { FRESHNESS_MARGIN_MS } = require('../cache/leases');

const RENEW_FRACTION = 0.2;

/**
 * Decide whether a cached credential should be renewed now.
 * Renewal is due when the remaining time is at or below 20% of the
 * original lifetime (lease.md 4.6).
 *
 * @param {object} entry cache entry
 * @param {number} now epoch milliseconds
 * @returns {boolean}
 */
function shouldRenew(entry, now = Date.now()) {
  if (!entry || !entry.expiresAt || !entry.issuedAt) {
    return false;
  }
  const lifetime = entry.expiresAt - entry.issuedAt;
  if (lifetime <= 0) {
    return false;
  }
  return entry.expiresAt - now <= RENEW_FRACTION * lifetime;
}

/**
 * Apply a successful renewal response to a cache entry: record the new
 * lease id and move the expiry (and freshness window) to the new lease
 * (lease.md 4.6).
 *
 * @param {object} entry cache entry
 * @param {object} response renewal response from Vault
 * @param {number} now epoch milliseconds
 */
function applyRenewal(entry, response, now) {
  if (!response) {
    return;
  }
  if (response.value) {
    entry.value = response.value;
  }
  if (response.leaseId) {
    entry.leaseId = response.leaseId;
  }
  const leaseDuration = response.leaseDuration || entry.leaseDuration;
  entry.issuedAt = now;
  entry.leaseDuration = leaseDuration;
  entry.expiresAt = response.expiresAt || now + leaseDuration * 1000;
  entry.validUntil = entry.expiresAt - FRESHNESS_MARGIN_MS;
  entry.staleSpent = false;
}

/**
 * Renew every due entry in the cache.
 * A failed renewal is surfaced and the entry is dropped so it is never
 * served from a failed renewal (lease.md 4.6).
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
      applyRenewal(entry, response, now);
      renewed.push(key);
    } catch (err) {
      cache.entries.delete(key);
      failed.push({ key, error: err });
    }
  }
  return { renewed, failed };
}

module.exports = {
  shouldRenew,
  renewDue,
  applyRenewal,
};
