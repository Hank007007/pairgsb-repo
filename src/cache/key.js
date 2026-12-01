'use strict';

const { getHeader } = require('../http/headers');

// Headers the cache does not retain on its own; a Vary naming any of them
// cannot be honoured.
const UNRETAINED_VARY = new Set(['authorization', 'cookie', 'x-forwarded-for', 'x-request-id']);

// Union of header names named across every Vary line. Names keep their original
// spelling here; comparisons everywhere else are case-insensitive.
function varyNames(resp) {
  const names = new Set();
  const lines = (resp && resp.lines) || [];
  for (const line of lines) {
    if (typeof line !== 'string') continue;
    const colon = line.indexOf(':');
    if (colon === -1) continue;
    if (line.slice(0, colon).trim().toLowerCase() !== 'vary') continue;
    for (const name of line.slice(colon + 1).split(',')) {
      const trimmed = name.trim();
      if (trimmed) names.add(trimmed);
    }
  }
  return names;
}

// Lower-cased Vary names in stable (case-insensitive lexical) order. Returns
// `null` when the response cannot be cached because of its Vary.
function sortedVary(resp) {
  const names = Array.from(varyNames(resp), (name) => name.toLowerCase());
  for (const name of names) {
    if (name === '*' || UNRETAINED_VARY.has(name)) return null;
  }
  return names.sort();
}

// The value a request contributes for one varied header: repeated occurrences
// joined in arrival order with ", ". Absence is represented as `null`; a
// present-but-empty value stays an empty string (docs/cache-key.md section 2.3).
function requestHeaderValue(req, lowerName) {
  const value = getHeader((req && req.headers) || {}, lowerName);
  return value === undefined ? null : value;
}

// The canonical cache key for an exchange: upper-cased method, the request
// target verbatim (raw query string), then the values of the headers named by
// the response's Vary in header-name order. Returns `null` when the Vary is
// uncacheable.
function buildKey(req, resp) {
  const names = sortedVary(resp);
  if (names === null) return null;
  const method = String((req && req.method) || 'GET').toUpperCase();
  const target = String((req && req.target) || '/');
  const parts = [];
  for (const name of names) {
    const value = requestHeaderValue(req, name);
    // Absent header: bare name. Present-but-empty value: name with an empty
    // colon segment. These must not collide (docs/cache-key.md section 2.3).
    parts.push(value === null ? name : name + ':' + value);
  }
  return parts.length ? method + ' ' + target + ' ' + parts.join(';') : method + ' ' + target;
}

// Key derivation from an already-known (validated) lower-cased Vary list; used
// by the storage layer so it does not need to re-parse the response.
function keyFor(req, varyList) {
  const method = String((req && req.method) || 'GET').toUpperCase();
  const target = String((req && req.target) || '/');
  const names = (varyList || []).slice().sort();
  const parts = [];
  for (const name of names) {
    const lower = String(name).toLowerCase();
    const value = requestHeaderValue(req, lower);
    parts.push(value === null ? lower : lower + ':' + value);
  }
  return parts.length ? method + ' ' + target + ' ' + parts.join(';') : method + ' ' + target;
}

module.exports = { buildKey, keyFor, varyNames, sortedVary, UNRETAINED_VARY };
