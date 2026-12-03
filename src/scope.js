'use strict';

/**
 * Restrict a compiled query to a single tenant.
 *
 * The predicate is attached to the existing WHERE clause when there is one,
 * otherwise it is inserted ahead of RETURN.
 */
function injectTenant(cypher, params, tenant) {
  const predicate = `n.tenant = '${tenant}'`;
  let scoped;

  if (/\bWHERE\b/.test(cypher)) {
    scoped = cypher.replace(/\bWHERE\b/, (match) => `${match} ${predicate} AND`);
  } else {
    scoped = cypher.replace(/\bRETURN\b/, (match) => `WHERE ${predicate}\n${match}`);
  }

  return {
    cypher: scoped,
    params: { ...params },
  };
}

module.exports = {
  injectTenant,
};
