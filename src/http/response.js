'use strict';

const { parseLines, normalizeValue } = require('./headers');

// Parse the Cache-Control field value into a directive map. A bare directive
// maps to `true`; `name=value` maps to the value as a string with optional
// surrounding quotes removed.
function parseCacheControl(value) {
  const directives = {};
  for (const part of String(value == null ? '' : value).split(',')) {
    const piece = part.trim();
    if (!piece) continue;
    const eq = piece.indexOf('=');
    if (eq === -1) {
      directives[piece.toLowerCase()] = true;
      continue;
    }
    const name = piece.slice(0, eq).trim().toLowerCase();
    let val = piece.slice(eq + 1).trim();
    if (val.length >= 2 && val.startsWith('"') && val.endsWith('"')) {
      val = val.slice(1, -1);
    }
    if (name) directives[name] = val;
  }
  return directives;
}

// Parse a raw origin response: { status, headers: string[], body }.
function parseResponse(raw) {
  const source = raw || {};
  const lines = Array.isArray(source.headers) ? source.headers : [];
  const headers = parseLines(lines);

  let cacheControlText = '';
  let hasCookie = false;
  let date;
  let expires;
  let etag;
  let lastModified;

  for (const line of lines) {
    if (typeof line !== 'string') continue;
    const colon = line.indexOf(':');
    if (colon === -1) continue;
    const name = line.slice(0, colon).trim().toLowerCase();
    const value = normalizeValue(line.slice(colon + 1));
    if (name === 'cache-control') {
      cacheControlText = cacheControlText ? cacheControlText + ', ' + value : value;
    } else if (name === 'set-cookie') {
      hasCookie = true;
    } else if (name === 'date') {
      date = value;
    } else if (name === 'expires') {
      expires = value;
    } else if (name === 'etag') {
      etag = value;
    } else if (name === 'last-modified') {
      lastModified = value;
    }
  }

  return {
    status: Number(source.status) || 0,
    headers,
    lines,
    cacheControl: parseCacheControl(cacheControlText),
    cacheControlText,
    hasCookie,
    date,
    expires,
    etag,
    lastModified,
    body: source.body === undefined || source.body === null ? '' : source.body,
  };
}

module.exports = { parseResponse, parseCacheControl };
