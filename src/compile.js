'use strict';

const { assertIdentifier, assertQueryShape, ValidationError } = require('./validate');
const { DEFAULT_LIMIT, DEFAULT_SKIP } = require('./params');

const MAX_LIMIT = 1000;
const MAX_SKIP = 1000;

/**
 * Render a validated dotted property path as backticked segments.
 */
function backtickPath(path) {
  return path
    .split('.')
    .map((segment) => `\`${segment}\``)
    .join('.');
}

/**
 * Validate a pagination value against the contract range.
 */
function assertPageValue(value, field, min, max) {
  if (!Number.isInteger(value) || value < min || value > max) {
    throw new ValidationError(`${field} must be an integer between ${min} and ${max}`);
  }
  return value;
}

/**
 * Compile one structured query into Cypher text and driver parameters.
 *
 * Every client-supplied value (property values, tenant, limit, skip) is
 * bound as a parameter. Only validated identifiers appear in the text.
 */
function compileQuery(spec, tenant) {
  assertQueryShape(spec);

  const label = assertIdentifier(spec.label, 'label');
  const params = { tenant };
  const predicates = ['n.tenant = $tenant'];

  let match;
  if (spec.relType !== undefined) {
    const relType = assertIdentifier(spec.relType, 'relType');
    match =
      spec.direction === 'in'
        ? `MATCH (n:\`${label}\`)<-[\`${relType}\`]-(m)`
        : `MATCH (n:\`${label}\`)-[\`${relType}\`]->(m)`;
  } else {
    match = `MATCH (n:\`${label}\`)`;
  }

  if (spec.props !== undefined) {
    let index = 0;
    for (const [key, value] of Object.entries(spec.props)) {
      assertIdentifier(key, `props.${key}`, { allowPath: true });
      const param = `prop${index}`;
      predicates.push(`n.${backtickPath(key)} = $${param}`);
      params[param] = value;
      index += 1;
    }
  }

  const parts = [match, `WHERE ${predicates.join(' AND ')}`, 'RETURN n'];

  if (spec.orderBy !== undefined) {
    assertIdentifier(spec.orderBy, 'orderBy', { allowPath: true });
    const direction = String(spec.order || 'asc').toUpperCase() === 'DESC' ? 'DESC' : 'ASC';
    parts.push(`ORDER BY n.${backtickPath(spec.orderBy)} ${direction}`);
  }

  const limit =
    spec.limit === undefined || spec.limit === null
      ? DEFAULT_LIMIT
      : assertPageValue(spec.limit, 'limit', 1, MAX_LIMIT);
  const skip =
    spec.skip === undefined || spec.skip === null
      ? DEFAULT_SKIP
      : assertPageValue(spec.skip, 'skip', 0, MAX_SKIP);
  params.limit = limit;
  params.skip = skip;
  parts.push('SKIP $skip LIMIT $limit');

  return {
    cypher: parts.join('\n'),
    params,
  };
}

module.exports = {
  MAX_LIMIT,
  MAX_SKIP,
  compileQuery,
};
