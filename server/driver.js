'use strict';

/**
 * Development driver.
 *
 * Accepts compiled Cypher text and driver parameters and returns an empty
 * result set. To connect a real Neo4j instance, pass an object exposing
 * `run(cypher, params)` (and optionally `close()`) to `createApp`.
 */
function createNullDriver() {
  const calls = [];

  return {
    calls,
    async run(cypher, params) {
      calls.push({ cypher, params });
      return { records: [] };
    },
    async close() {},
  };
}

module.exports = {
  createNullDriver,
};
