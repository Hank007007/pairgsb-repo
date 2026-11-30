'use strict';

const { parseResponse } = require('../http/response');
const { parseLines } = require('../http/headers');
const { legacyKey, varyNames } = require('../cache/key');
const { isStorable, freshness } = require('../cache/policy');

// Requests arrive either as a header map or as raw header lines; give every
// downstream stage the parsed form.
function normalizeHeaders(headers) {
  if (Array.isArray(headers)) return parseLines(headers);
  return headers || {};
}

function ageOf(entry, now) {
  return Math.max(0, Math.floor((now - entry.storedAt) / 1000));
}

function withAge(lines, age) {
  return lines.concat(['Age: ' + String(age)]);
}

// Serve a request through the cache. `origin` is called as origin(req) and
// resolves to a raw response `{ status, headers: string[], body }`.
async function handle(req, origin, store) {
  const request = {
    method: String((req && req.method) || 'GET').toUpperCase(),
    target: String((req && req.target) || '/'),
    headers: normalizeHeaders(req && req.headers),
  };

  const key = legacyKey(request);
  const now = store.clock();
  const existing = store.get(key);

  if (existing) {
    const age = ageOf(existing, now);
    return {
      status: existing.resp.status,
      headers: withAge(existing.resp.lines, age),
      body: existing.resp.body,
      key,
      hit: true,
    };
  }

  const raw = await origin(request);

  if (raw && Number(raw.status) === 304) {
    if (!existing) {
      return { status: 304, headers: raw.headers || [], body: '', key, hit: false };
    }
    const merged = Object.assign({}, parseResponse(raw).headers);
    const lines = Object.keys(merged).map((name) => name + ': ' + merged[name]);
    const updated = Object.assign({}, existing.resp, { headers: merged, lines });
    store.put(key, request, updated, varyNames(existing.resp), freshness(existing.resp, now));
    return {
      status: existing.resp.status,
      headers: withAge(lines, ageOf({ storedAt: now }, now)),
      body: existing.resp.body,
      key,
      hit: true,
      revalidated: true,
    };
  }

  const resp = parseResponse(raw);
  const ttl = freshness(resp, now);

  if (isStorable(resp, request)) {
    store.put(key, request, resp, Object.keys(request.headers), ttl);
  }

  return {
    status: resp.status,
    headers: withAge(resp.lines, 0),
    body: resp.body,
    key,
    hit: false,
  };
}

module.exports = { handle };
