'use strict';

const DEFAULT_LIMIT = 20;
const DEFAULT_SKIP = 0;

/**
 * Translate the pagination fields of a query into a Cypher tail.
 *
 * Returns the clause text plus any bound parameters that belong to it.
 */
function bindPagination(spec) {
  const limit = parseInt(spec.limit, 10) || spec.limit || DEFAULT_LIMIT;
  const skip = parseInt(spec.skip, 10) || spec.skip || DEFAULT_SKIP;

  return {
    clause: `SKIP ${skip} LIMIT ${limit}`,
    params: {},
  };
}

module.exports = {
  DEFAULT_LIMIT,
  DEFAULT_SKIP,
  bindPagination,
};
