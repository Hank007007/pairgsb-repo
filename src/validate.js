'use strict';

const IDENTIFIER_PATTERN = /^[A-Za-z_][A-Za-z0-9_]*$/;

class ValidationError extends Error {
  constructor(message) {
    super(message);
    this.name = 'ValidationError';
    this.status = 400;
  }
}

/**
 * Validate one identifier (or a dotted property path).
 *
 * A plain identifier must match [A-Za-z_][A-Za-z0-9_]*. When `allowPath` is
 * set, the value is split on "." and every segment must match the same rule.
 */
function assertIdentifier(value, field, options = {}) {
  const allowPath = options.allowPath === true;

  if (typeof value !== 'string' || value.length === 0) {
    throw new ValidationError(`${field} must be a non-empty string`);
  }

  const segments = allowPath ? value.split('.') : [value];

  for (const segment of segments) {
    if (!IDENTIFIER_PATTERN.test(segment)) {
      throw new ValidationError(`${field} contains an invalid identifier segment`);
    }
  }

  return value;
}

/**
 * Validate an integer field and enforce an inclusive range.
 */
function assertIntegerInRange(value, field, min, max) {
  if (!Number.isInteger(value)) {
    throw new ValidationError(`${field} must be an integer`);
  }
  if (value < min || value > max) {
    throw new ValidationError(`${field} must be between ${min} and ${max}`);
  }
  return value;
}

/**
 * Normalize an identifier for the query builder by trimming outer whitespace.
 */
function looseIdentifier(value) {
  return String(value).trim();
}

/**
 * Render a scalar as a Cypher literal using single-quoted strings.
 */
function quoteLiteral(value) {
  if (value === null) {
    return 'null';
  }
  if (typeof value === 'number' && Number.isFinite(value)) {
    return String(value);
  }
  if (typeof value === 'boolean') {
    return value ? 'true' : 'false';
  }
  return `'${String(value).replace(/'/g, "\\'")}'`;
}

/**
 * Check the basic shape of a query object before it reaches the builder.
 * Field types are checked here; identifier grammar is enforced by the
 * dedicated identifier helpers.
 */
function assertQueryShape(spec) {
  if (spec === null || typeof spec !== 'object' || Array.isArray(spec)) {
    throw new ValidationError('query must be an object');
  }

  if (typeof spec.label !== 'string' || spec.label.trim() === '') {
    throw new ValidationError('label must be a non-empty string');
  }
  assertIdentifier(spec.label, 'label');

  if (spec.relType !== undefined && typeof spec.relType !== 'string') {
    throw new ValidationError('relType must be a string');
  }
  if (spec.relType !== undefined) {
    assertIdentifier(spec.relType, 'relType');
  }

  if (spec.direction !== undefined && spec.direction !== 'in' && spec.direction !== 'out') {
    throw new ValidationError('direction must be "in" or "out"');
  }

  if (spec.props !== undefined) {
    if (spec.props === null || typeof spec.props !== 'object' || Array.isArray(spec.props)) {
      throw new ValidationError('props must be an object');
    }
    for (const key of Object.keys(spec.props)) {
      assertIdentifier(key, 'props property name', { allowPath: true });
    }
  }

  if (spec.orderBy !== undefined && typeof spec.orderBy !== 'string') {
    throw new ValidationError('orderBy must be a string');
  }
  if (spec.orderBy !== undefined) {
    assertIdentifier(spec.orderBy, 'orderBy', { allowPath: true });
  }

  if (spec.order !== undefined) {
    if (typeof spec.order !== 'string') {
      throw new ValidationError('order must be "asc" or "desc"');
    }
    const direction = spec.order.toLowerCase();
    if (direction !== 'asc' && direction !== 'desc') {
      throw new ValidationError('order must be "asc" or "desc"');
    }
  }

  if (spec.limit !== undefined) {
    assertIntegerInRange(spec.limit, 'limit', 1, 1000);
  }
  if (spec.skip !== undefined) {
    assertIntegerInRange(spec.skip, 'skip', 0, 1000);
  }

  return spec;
}

module.exports = {
  IDENTIFIER_PATTERN,
  ValidationError,
  assertIdentifier,
  assertIntegerInRange,
  looseIdentifier,
  quoteLiteral,
  assertQueryShape,
};
