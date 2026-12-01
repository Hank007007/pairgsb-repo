'use strict';

const { sortedVary } = require('./key');
const { getHeader } = require('../http/headers');

// Status codes that may cache with default freshness (which is 0 here, i.e.
// they require revalidation without explicit freshness).
const DEFAULT_STATUSES = new Set([200, 203, 204, 206, 300, 301, 404, 405, 410, 414, 501]);

// A legal directive value is a non-negative integer (leading whitespace ok).
function isNonNegativeInteger(value) {
  return typeof value === 'string' && /^[ \t]*\d+$/.test(value);
}

// Whether the request carries credentials that never enter the cache key.
function hasCredentials(req) {
  const headers = (req && req.headers) || {};
  return getHeader(headers, 'authorization') !== undefined ||
    getHeader(headers, 'cookie') !== undefined;
}

// Resolve the explicit freshness lifetime in seconds.
// Returns null when the response gives no usable explicit freshness. An
// illegal value (e.g. `s-maxage=abc`, `max-age=-1`) is not treated as
// absent: the result is `{ illegal: true }` so the caller must not fall
// back to defaults or treat the response as permanently fresh.
function resolveFreshness(resp, recvTime) {
  if (!resp) return null;
  const cc = resp.cacheControl || {};

  if (cc['s-maxage'] !== undefined) {
    if (!isNonNegativeInteger(cc['s-maxage'])) return { illegal: true };
    return { ttl: Number(cc['s-maxage']) };
  }
  if (cc['max-age'] !== undefined) {
    if (!isNonNegativeInteger(cc['max-age'])) return { illegal: true };
    return { ttl: Number(cc['max-age']) };
  }

  if (resp.expires) {
    const exp = Date.parse(resp.expires);
    if (Number.isNaN(exp)) return null;
    const base = resp.date ? Date.parse(resp.date) : recvTime;
    if (Number.isNaN(base)) return null;
    return { ttl: Math.max(0, Math.floor((exp - base) / 1000)) };
  }
  return null;
}

// Decide whether a parsed exchange (request + response) may enter the shared
// cache and, when it may, report the lifetime to store. `req` is
// `{ method, headers }`, `resp` is the output of parseResponse.
function evaluate(resp, req, recvTime) {
  if (!resp) return { storable: false, ttl: 0, reason: 'no-response' };
  const method = String((req && req.method) || 'GET').toUpperCase();
  if (method !== 'GET' && method !== 'HEAD') {
    return { storable: false, ttl: 0, reason: 'method' };
  }

  const cc = resp.cacheControl || {};
  if (cc['no-store'] !== undefined || cc.private !== undefined || resp.hasCookie) {
    return { storable: false, ttl: 0, reason: 'forbidden' };
  }

  if (hasCredentials(req)) {
    if (cc.public === undefined || cc['s-maxage'] === undefined ||
        !isNonNegativeInteger(cc['s-maxage'])) {
      return { storable: false, ttl: 0, reason: 'credentials' };
    }
  }

  if (sortedVary(resp) === null) {
    return { storable: false, ttl: 0, reason: 'vary' };
  }

  // `no-cache` is storable but must be revalidated on every use (ttl 0).
  if (cc['no-cache'] !== undefined) return { storable: true, ttl: 0 };

  const resolved = resolveFreshness(resp, recvTime);
  if (resolved) {
    if (resolved.illegal) return { storable: false, ttl: 0, reason: 'illegal-freshness' };
    return { storable: true, ttl: resolved.ttl };
  }

  // No explicit freshness: only the status codes in section 1.4 may enter, with the
  // configured default of 0 (revalidate on every use).
  if (DEFAULT_STATUSES.has(resp.status)) return { storable: true, ttl: 0 };
  return { storable: false, ttl: 0, reason: 'no-freshness' };
}

// Boolean convenience wrapper around the full evaluation result.
function isStorable(resp, req) {
  return evaluate(resp, req, Date.now()).storable;
}

module.exports = {
  isStorable,
  evaluate,
  resolveFreshness,
  hasCredentials,
  isNonNegativeInteger,
  DEFAULT_STATUSES,
};
