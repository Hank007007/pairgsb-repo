'use strict';

// Value normalization shared by every header-parsing entry point.
// Byte-wise comparison: trim leading/trailing OWS (spaces and tabs) only,
// leave interior whitespace and casing untouched.
function normalizeValue(value) {
  return String(value == null ? '' : value).replace(/^[ \t]+/, '').replace(/[ \t]+$/, '');
}

// Case-insensitive lookup in a header map. Returns the value, or `undefined`
// when the field is absent (an empty string stays a present empty string).
function getHeader(headers, name) {
  if (!headers) return undefined;
  const own = Object.prototype.hasOwnProperty;
  const wanted = String(name).toLowerCase();
  for (const key of Object.keys(headers)) {
    if (key.toLowerCase() === wanted && own.call(headers, key)) return headers[key];
  }
  return undefined;
}

// Turn a list of "Name: value" lines into a header object. Names are folded to
// lower case; repeated names are joined in arrival order with ", ".
function parseLines(lines) {
  const headers = {};
  for (const line of lines || []) {
    if (typeof line !== 'string') continue;
    const colon = line.indexOf(':');
    if (colon === -1) continue;
    const name = line.slice(0, colon).trim().toLowerCase();
    if (!name) continue;
    const value = normalizeValue(line.slice(colon + 1));
    if (Object.prototype.hasOwnProperty.call(headers, name)) {
      headers[name] = headers[name] + ', ' + value;
    } else {
      headers[name] = value;
    }
  }
  return headers;
}

module.exports = { parseLines, normalizeValue, getHeader };
