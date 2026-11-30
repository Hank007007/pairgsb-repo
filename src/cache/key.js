'use strict';

// Headers the cache does not retain on its own; a Vary naming any of them
// cannot be honoured.
const UNRETAINED_VARY = new Set(['authorization', 'cookie', 'x-forwarded-for', 'x-request-id']);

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

// The canonical cache key for an exchange: method + request target + the values
// of the headers named by the response's Vary, header names sorted.
function buildKey(req, resp) {
  const method = String((req && req.method) || 'GET').toUpperCase();
  const target = String((req && req.target) || '/');
  const names = Array.from(varyNames(resp));
  const parts = [];
  for (const name of names) {
    if (name === '*') return null;
    if (UNRETAINED_VARY.has(name.toLowerCase())) return null;
  }
  names.sort((a, b) => {
    const al = a.toLowerCase();
    const bl = b.toLowerCase();
    return al < bl ? -1 : al > bl ? 1 : 0;
  });
  for (const name of names) {
    const headers = (req && req.headers) || {};
    const key = Object.keys(headers).find((k) => k.toLowerCase() === name.toLowerCase());
    const value = key === undefined ? '' : headers[key];
    parts.push(name.toLowerCase() + ':' + value);
  }
  return parts.length ? method + ' ' + target + ' ' + parts.join(';') : method + ' ' + target;
}

// The older key format still used by the request path.
function legacyKey(req) {
  const method = String((req && req.method) || 'GET').toUpperCase();
  const target = String((req && req.target) || '/');
  const q = target.indexOf('?');
  if (q === -1) return method + ' ' + target;
  const path = target.slice(0, q);
  const params = {};
  for (const pair of target.slice(q + 1).split('&')) {
    if (!pair) continue;
    const eq = pair.indexOf('=');
    const name = eq === -1 ? pair : pair.slice(0, eq);
    const value = eq === -1 ? '' : pair.slice(eq + 1);
    params[name] = value;
  }
  return method + ' ' + path + '?' + JSON.stringify(params);
}

module.exports = { buildKey, legacyKey, varyNames, UNRETAINED_VARY };
