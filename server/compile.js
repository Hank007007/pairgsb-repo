'use strict';

const { assertQueryShape } = require('../src/validate');
const { buildQuery } = require('../src/build');
const { injectTenant } = require('../src/scope');
const { buildKey } = require('./cache');

/**
 * Validate, compile, scope, and cache one query.
 *
 * Both entry points use this helper so a query produces identical Cypher and
 * parameters whether it is submitted alone or inside a batch.
 */
function compileQuery(spec, tenant, cache) {
  assertQueryShape(spec);

  const built = buildQuery(spec);
  const scoped = injectTenant(built.cypher, built.params, tenant);
  const key = buildKey(spec, tenant, scoped.cypher);

  let compiled = cache.get(key);
  if (!compiled) {
    cache.set(key, scoped);
    compiled = scoped;
  }

  return { key, compiled };
}

module.exports = {
  compileQuery,
};
