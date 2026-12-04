'use strict';

const crypto = require('node:crypto');

/**
 * Cache key for a compiled query.
 *
 * The key covers the tenant identity, the part of the query object that
 * affects compiled output, and a hash of the final compiled Cypher text.
 */
function buildKey(tenant, spec, cypher) {
  const structure = JSON.stringify({
    label: spec.label,
    relType: spec.relType,
    direction: spec.direction,
    props: spec.props,
    orderBy: spec.orderBy,
    order: spec.order,
    limit: spec.limit,
    skip: spec.skip,
  });

  return crypto
    .createHash('sha256')
    .update(String(tenant))
    .update('\0')
    .update(structure)
    .update('\0')
    .update(cypher)
    .digest('hex');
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
};
