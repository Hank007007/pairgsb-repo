'use strict';

const { assertQueryShape, ValidationError } = require('../../src/validate');
const { buildQuery } = require('../../src/build');
const { injectTenant } = require('../../src/scope');
const { buildKey } = require('../cache');
const { readJson, sendJson, sendError } = require('../http');

/**
 * POST /query
 *
 * Body: { "query": { ... } } (the query object may also be sent directly).
 * The tenant is taken from the session; a `tenant` field in the body is not
 * part of the query object and is ignored.
 */
async function queryRoute(req, res, ctx) {
  try {
    const body = await readJson(req);

    if (body === null || typeof body !== 'object' || Array.isArray(body)) {
      throw new ValidationError('request body must be an object');
    }

    const spec = body.query !== undefined ? body.query : body;

    assertQueryShape(spec);

    const key = buildKey(spec);
    let compiled = ctx.cache.get(key);

    if (!compiled) {
      const built = buildQuery(spec);
      compiled = injectTenant(built.cypher, built.params, ctx.session.tenant);
      ctx.cache.set(key, compiled);
    }

    const result = await ctx.driver.run(compiled.cypher, compiled.params);
    const rows = (result && result.records) || [];

    sendJson(res, 200, {
      rows,
      meta: {
        tenant: ctx.session.tenant,
        resultCount: rows.length,
      },
    });
  } catch (err) {
    const status = err.status || 500;
    sendError(res, status, err.message);
  }
}

module.exports = queryRoute;
