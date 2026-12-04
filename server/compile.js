'use strict';

const { compileQuery } = require('../src/compile');
const { buildKey } = require('./cache');

/**
 * Compile a query for a tenant, reusing the shared compiled-query cache.
 *
 * Both entry points (/query and /batch) go through this helper so that
 * validation, tenant scoping, parameter binding, and caching are identical.
 */
function resolveCompiled(spec, tenant, cache) {
  const compiled = compileQuery(spec, tenant);
  const key = buildKey(tenant, spec, compiled.cypher);

  const cached = cache.get(key);
  if (cached) {
    return cached;
  }

  cache.set(key, compiled);
  return compiled;
}

module.exports = {
  resolveCompiled,
};
