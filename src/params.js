'use strict';

const { assertIntegerInRange } = require('./validate');

const DEFAULT_LIMIT = 20;
const DEFAULT_SKIP = 0;

/**
 * Translate the pagination fields of a query into a Cypher tail.
 *
 * Returns the clause text plus any bound parameters that belong to it.
 */
function bindPagination(spec) {
  const limit = spec.limit === undefined
    ? DEFAULT_LIMIT
    : assertIntegerInRange(spec.limit, 'limit', 1, 1000);
  const skip = spec.skip === undefined
    ? DEFAULT_SKIP
    : assertIntegerInRange(spec.skip, 'skip', 0, 1000);

  return {
    clause: 'SKIP $skip LIMIT $limit',
    params: { skip, limit },
  };
}

module.exports = {
  DEFAULT_LIMIT,
  DEFAULT_SKIP,
  bindPagination,
};
