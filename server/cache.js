'use strict';

const crypto = require('node:crypto');

const STRUCTURE_FIELDS = [
  'label',
  'relType',
  'direction',
  'props',
  'orderBy',
  'order',
  'limit',
  'skip',
];

/**
 * Serialize a value deterministically so equivalent structures produce the
 * same key regardless of object property insertion order.
 */
function stableStringify(value) {
  if (value === undefined) {
    return 'null';
  }
  if (value === null || typeof value !== 'object') {
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) {
    return `[${value.map(stableStringify).join(',')}]`;
  }

  const keys = Object.keys(value).sort();
  return `{${keys
    .map((key) => `${JSON.stringify(key)}:${stableStringify(value[key])}`)
    .join(',')}}`;
}

/**
 * Keep only the request fields that can affect compiled output. Fields such
 * as a body-supplied `tenant` are deliberately excluded.
 */
function queryStructure(spec) {
  const structure = {};
  for (const field of STRUCTURE_FIELDS) {
    if (spec[field] !== undefined) {
      structure[field] = spec[field];
    }
  }
  return structure;
}

function hashText(text) {
  return crypto.createHash('sha256').update(String(text)).digest('hex');
}

/**
 * Cache key for a compiled query.
 */
function buildKey(spec, tenant, cypher) {
  return stableStringify({
    tenant,
    structure: queryStructure(spec),
    cypher: hashText(cypher || ''),
  });
}

/**
 * In-memory store for compiled query text and parameters.
 */
function createCache() {
  const store = new Map();

  return {
    get(key) {
      return store.get(key);
    },
    set(key, value) {
      store.set(key, value);
      return value;
    },
    has(key) {
      return store.has(key);
    },
    delete(key) {
      return store.delete(key);
    },
    clear() {
      store.clear();
    },
    get size() {
      return store.size;
    },
  };
}

module.exports = {
  buildKey,
  createCache,
  hashText,
  queryStructure,
  stableStringify,
};
