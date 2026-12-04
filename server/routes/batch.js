'use strict';

const { ValidationError } = require('../../src/validate');
const { resolveCompiled } = require('../compile');
const { readJson, sendJson, sendFailure } = require('../http');

const MAX_BATCH_SIZE = 50;

/**
 * POST /batch
 *
 * Body: { "queries": [ { ... }, { ... } ] }.
 * Every query goes through the same validation, tenant scoping, parameter
 * binding, and cache as the single-entry point. The tenant is taken from
 * the session; a `tenant` field in the body is ignored.
 */
async function batchRoute(req, res, ctx) {
  try {
    const body = await readJson(req);

    if (body === null || typeof body !== 'object' || Array.isArray(body)) {
      throw new ValidationError('request body must be an object');
    }

    const specs = body.queries;

    if (!Array.isArray(specs) || specs.length === 0) {
      throw new ValidationError('queries must be a non-empty array');
    }

    if (specs.length > MAX_BATCH_SIZE) {
      throw new ValidationError(`queries must contain at most ${MAX_BATCH_SIZE} entries`);
    }

    const compiledList = specs.map((spec) => resolveCompiled(spec, ctx.session.tenant, ctx.cache));
    const results = [];

    for (const compiled of compiledList) {
      const result = await ctx.driver.run(compiled.cypher, compiled.params);
      results.push({ rows: (result && result.records) || [] });
    }

    sendJson(res, 200, {
      results,
      meta: {
        tenant: ctx.session.tenant,
        resultCount: results.length,
      },
    });
  } catch (err) {
    sendFailure(res, err);
  }
}

module.exports = batchRoute;
