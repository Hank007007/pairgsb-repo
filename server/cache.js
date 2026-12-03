'use strict';

/**
 * Cache key for a compiled query.
 */
function buildKey(spec) {
  return JSON.stringify({
    label: spec.label,
    props: spec.props,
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
};
