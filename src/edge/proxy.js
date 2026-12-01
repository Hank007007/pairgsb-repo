'use strict';

const { parseResponse } = require('../http/response');
const { parseLines, getHeader } = require('../http/headers');
const { sortedVary } = require('../cache/key');
const { evaluate, hasCredentials } = require('../cache/policy');
const { storageKeyFor } = require('../cache/store');

// Requests arrive either as a header map or as raw header lines; give every
// downstream stage the parsed, lower-cased form.
function normalizeHeaders(headers) {
  if (Array.isArray(headers)) return parseLines(headers);
  const normalized = {};
  for (const [name, value] of Object.entries(headers || {})) {
    const lower = name.toLowerCase();
    if (Object.prototype.hasOwnProperty.call(normalized, lower)) {
      normalized[lower] = normalized[lower] + ', ' + value;
    } else {
      normalized[lower] = value;
    }
  }
  return normalized;
}

function ageOf(entry, now) {
  return Math.max(0, Math.floor((now - entry.storedAt) / 1000));
}

// Attach the current Age header, never duplicating one from the origin.
function withAge(lines, age) {
  return lines
    .filter((line) => !/^age\s*:/i.test(line))
    .concat(['Age: ' + String(age)]);
}

// A stored partial response can only serve a request that asks for exactly
// the same byte range; any other Range request must go to the origin.
function rangeUsable(entry, request) {
  if (entry.resp.status !== 206) return true;
  const requested = getHeader(request.headers, 'range');
  if (requested === undefined) return false;
  const contentRange = getHeader(entry.resp.headers, 'content-range');
  const match = /^bytes\s+(\d+)-(\d+)(?:\/\d+|\s*)$/i.exec(String(contentRange || ''));
  if (!match) return false;
  const asked = /^bytes=(\d+)-(\d+)$/i.exec(requested.trim());
  if (!asked) return false;
  return asked[1] === match[1] && asked[2] === match[2];
}

// A hit is only allowed when the credential dimension matches: credentialed
// and anonymous requests must never share an entry (DESIGN.md section 6).
function credentialsUsable(entry, request) {
  return Boolean(entry.credentialed) === hasCredentials(request);
}

// Conditional headers for a revalidation fetch.
function conditionalRequest(request, entry) {
  const headers = Object.assign({}, request.headers);
  if (entry.resp.etag) headers['if-none-match'] = entry.resp.etag;
  if (entry.resp.lastModified) headers['if-modified-since'] = entry.resp.lastModified;
  return Object.assign({}, request, { headers });
}

// Merge a 304 into the stored response. The stored Vary and Cache-Control are
// authoritative for the cache; the 304 may only override other fields.
function mergeRevalidation(entry, notModified) {
  const validation = parseResponse(notModified);
  const validationLines = validation.lines.filter((line) => {
    const colon = line.indexOf(':');
    const name = colon === -1 ? '' : line.slice(0, colon).trim().toLowerCase();
    return name !== 'vary' && name !== 'cache-control';
  });
  const lines = entry.resp.lines
    .filter((line) => !/^age\s*:/i.test(line))
    .concat(validationLines);
  return parseResponse(Object.assign({}, entry.resp, { headers: lines, lines }));
}

// Serve a request through the cache. `origin` is called as origin(req) and
// resolves to a raw response `{ status, headers: string[], body }`.
async function handle(req, origin, store) {
  const request = {
    method: String((req && req.method) || 'GET').toUpperCase(),
    target: String((req && req.target) || '/'),
    headers: normalizeHeaders(req && req.headers),
  };

  const now = store.clock();
  const existing = store.lookup(request);
  const generationAtFetch = store.generation;

  if (existing && credentialsUsable(existing, request) && rangeUsable(existing, request)) {
    const age = ageOf(existing, now);
    const fresh = age < existing.ttlAtStore;
    if (fresh) {
      return {
        status: existing.resp.status,
        headers: withAge(existing.resp.lines, age),
        body: existing.resp.body,
        key: existing.key,
        hit: true,
      };
    }

    // Stale entry: revalidate at the origin before serving again.
    const checked = await origin(conditionalRequest(request, existing));
    if (checked && Number(checked.status) === 304) {
      const merged = mergeRevalidation(existing, checked);
      const decision = evaluate(merged, request, store.clock());
      if (decision.storable) {
        const credentialed = hasCredentials(request);
        const key = storageKeyFor(request, existing.vary, credentialed);
        const stored = store.put(
          key,
          request,
          merged,
          existing.vary,
          decision.ttl,
          generationAtFetch,
          credentialed
        );
        if (stored) {
          return {
            status: merged.status,
            headers: withAge(merged.lines, 0),
            body: merged.body,
            key,
            hit: true,
            revalidated: true,
          };
        }
      }
      // A purge raced the revalidation (or the merged response is no longer
      // storable): do not resurrect anything; pass the 304 through untouched.
      return { status: 304, headers: checked.headers || [], body: '', key: existing.key, hit: false };
    }

    // A full origin response replaces the stale entry after fresh evaluation.
    const resp = parseResponse(checked);
    // A full response to a Range request cannot be cached, so the stale 206
    // partial must be dropped rather than left to be served later.
    if (getHeader(request.headers, 'range') !== undefined && resp.status !== 206) {
      store.delete(existing.key);
    }
    return storeAndRespond(request, resp, store, generationAtFetch);
  }

  // No usable entry (or one that this request is not allowed to see).
  const raw = await origin(request);

  // An unsolicited 304 has nothing to merge into; pass it through.
  if (raw && Number(raw.status) === 304) {
    return { status: 304, headers: raw.headers || [], body: '', key: '', hit: false };
  }

  return storeAndRespond(request, parseResponse(raw), store, generationAtFetch);
}

// Re-evaluate storability and the key for an origin response, store it when
// allowed, and build the externally visible response.
function storeAndRespond(request, resp, store, generationAtFetch) {
  const decision = evaluate(resp, request, store.clock());
  let key = '';
  // A full response to a Range request carries no byte-coverage metadata for
  // this key; caching it would overwrite a stored 206 (or be served to a
  // different Range later). Only 206 entries tied to an explicit range cache.
  const isRangeRequest = getHeader(request.headers, 'range') !== undefined;
  const rangeSafe = !isRangeRequest || resp.status === 206;
  if (decision.storable && rangeSafe) {
    const vary = sortedVary(resp) || [];
    const credentialed = hasCredentials(request);
    key = storageKeyFor(request, vary, credentialed);
    const stored = store.put(
      key,
      request,
      resp,
      vary,
      decision.ttl,
      generationAtFetch,
      credentialed
    );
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
