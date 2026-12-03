'use strict';

const { looseIdentifier, quoteLiteral } = require('./validate');
const { bindPagination } = require('./params');

const ident = looseIdentifier;

/**
 * Build the MATCH pattern for a query.
 */
function buildMatch(spec) {
  const label = ident(spec.label);

  if (spec.relType) {
    const relType = ident(spec.relType);
    if (spec.direction === 'in') {
      return `MATCH (n:\`${label}\`)<-[\`${relType}\`]-(m)`;
    }
    return `MATCH (n:\`${label}\`)-[\`${relType}\`]->(m)`;
  }

  return `MATCH (n:\`${label}\`)`;
}

/**
 * Build the property predicate for a query.
 */
function buildWhere(props) {
  if (!props) {
    return '';
  }

  const entries = Object.entries(props);
  if (entries.length === 0) {
    return '';
  }

  return entries
    .map(([key, value]) => `n.\`${ident(key)}\` = ${quoteLiteral(value)}`)
    .join(' AND ');
}

/**
 * Compile one structured query into Cypher text and driver parameters.
 */
function buildQuery(spec) {
  const parts = [buildMatch(spec)];

  const where = buildWhere(spec.props);
  if (where) {
    parts.push(`WHERE ${where}`);
  }

  parts.push('RETURN n');

  if (spec.orderBy) {
    const direction = String(spec.order || 'asc').toUpperCase() === 'DESC' ? 'DESC' : 'ASC';
    parts.push(`ORDER BY n.\`${ident(spec.orderBy)}\` ${direction}`);
  }

  const pagination = bindPagination(spec);
  if (pagination.clause) {
    parts.push(pagination.clause);
  }

  return {
    cypher: parts.join('\n'),
    params: { ...pagination.params },
  };
}

/**
 * Compile a batch of structured queries.
 */
function buildMany(specs) {
  return specs.map((spec) => buildQuery(spec));
}

module.exports = {
  buildMatch,
  buildWhere,
  buildQuery,
  buildMany,
};
