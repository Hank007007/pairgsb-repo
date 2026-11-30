'use strict';

// Value normalization shared by every header-parsing entry point.
function normalizeValue(value) {
  return String(value == null ? '' : value)
    .replace(/^ +/, '')
    .replace(/ +$/, '')
    .replace(/\s+/g, ' ');
}

// Turn a list of "Name: value" lines into a header object.
function parseLines(lines) {
  const headers = {};
  for (const line of lines || []) {
    if (typeof line !== 'string') continue;
    const colon = line.indexOf(':');
    if (colon === -1) continue;
    const name = line.slice(0, colon).trim();
    if (!name) continue;
    headers[name] = normalizeValue(line.slice(colon + 1));
  }
  return headers;
}

module.exports = { parseLines, normalizeValue };
