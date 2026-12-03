'use strict';

const { ValidationError } = require('../../src/validate');
const { buildMany } = require('../../src/build');
const { buildKey } = require('../cache');
const { readJson, sendJson, sendError } = require('../http');

const MAX_BATCH_SIZE = 50;

/**
 * POST /batch
 *
 * Body: { "queries": [ { ... }, { ... } ] }.
 * The tenant is taken from the session; a `tenant` field in the body is
 * ignored.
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

    for (const spec of specs) {
      if (spec === null || typeof spec !== 'object' || Array.isArray(spec)) {
        throw new ValidationError('each query must be an object');
      }
      if (typeof spec.label !== 'string' || spec.label.trim() === '') {
        throw new ValidationError('label must be a non-empty string');
      }
    }

    const built = buildMany(specs);
    const results = [];

    for (let index = 0; index < specs.length; index += 1) {
      const key = buildKey(specs[index]);
      let compiled = ctx.cache.get(key);

      if (!compiled) {
        compiled = built[index];
        ctx.cache.set(key, compiled);
      }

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
    sendError(res, err.status || 500, err.message);
  }
}

module.exports = batchRoute;
