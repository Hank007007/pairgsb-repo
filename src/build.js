'use strict';

const { assertIdentifier, assertQueryShape } = require('./validate');
const { bindPagination } = require('./params');

/**
 * Render a validated dotted property path as a Cypher access path.
 */
function propertyAccess(path) {
  return path
    .split('.')
    .map((segment) => `\`${segment}\``)
    .join('.');
}

/**
 * Build the MATCH pattern for a query.
 */
function buildMatch(spec) {
  const label = assertIdentifier(spec.label, 'label');

  if (spec.relType) {
    const relType = assertIdentifier(spec.relType, 'relType');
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
function buildWhere(props, params = {}) {
  if (!props) {
    return '';
  }

  const entries = Object.entries(props);
  if (entries.length === 0) {
    return '';
  }

  return entries
    .map(([key, value], index) => {
      assertIdentifier(key, 'props property name', { allowPath: true });
      const name = `prop_${index}`;
      params[name] = value;
      return `n.${propertyAccess(key)} = $${name}`;
    })
    .join(' AND ');
}

/**
 * Compile one structured query into Cypher text and driver parameters.
 */
function buildQuery(spec) {
  assertQueryShape(spec);
  const pagination = bindPagination(spec);
  const params = {};
  const parts = [buildMatch(spec)];

  const where = buildWhere(spec.props, params);
  if (where) {
    parts.push(`WHERE ${where}`);
  }

  parts.push('RETURN n');

  if (spec.orderBy) {
    const orderBy = assertIdentifier(spec.orderBy, 'orderBy', { allowPath: true });
    const direction = String(spec.order || 'asc').toLowerCase() === 'desc' ? 'DESC' : 'ASC';
    parts.push(`ORDER BY n.${propertyAccess(orderBy)} ${direction}`);
  }

  if (pagination.clause) {
    parts.push(pagination.clause);
  }

  return {
    cypher: parts.join('\n'),
    params: { ...params, ...pagination.params },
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
