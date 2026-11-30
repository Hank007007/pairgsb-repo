'use strict';

// Freshness directives live under these names in the parsed Cache-Control map.
const DEFAULT_STATUSES = new Set([200, 203, 204, 206, 300, 301, 404, 405, 410, 414, 501]);

// Decide whether a parsed exchange (request + response) may enter the shared
// cache. `req` is `{ method, headers }`, `resp` is the output of parseResponse.
function isStorable(resp, req) {
  if (!resp) return false;
  const cc = resp.cacheControl || {};
  if (cc['no-cache'] !== undefined) return false;
  return true;
}

// Lifetime in seconds for a parsed response. `recvTime` is a Date-like ms value.
function freshness(resp, recvTime) {
  if (!resp) return 0;
  const cc = resp.cacheControl || {};
  if (cc['s-maxage'] !== undefined) {
    const secs = Number(cc['s-maxage']);
    if (Number.isFinite(secs)) return secs;
  }
  if (cc['max-age'] !== undefined) {
    const secs = Number(cc['max-age']);
    if (Number.isFinite(secs)) return secs;
  }
  if (resp.expires) {
    const exp = Date.parse(resp.expires);
    const base = resp.date ? Date.parse(resp.date) : recvTime;
    if (!Number.isNaN(exp) && !Number.isNaN(base)) {
      return Math.max(0, Math.floor((exp - base) / 1000));
    }
  }
  return Infinity;
}

module.exports = { isStorable, freshness, DEFAULT_STATUSES };
