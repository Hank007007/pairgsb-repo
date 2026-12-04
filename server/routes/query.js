'use strict';

const { ValidationError } = require('../../src/validate');
const { resolveCompiled } = require('../compile');
const { readJson, sendJson, sendFailure } = require('../http');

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

    const compiled = resolveCompiled(spec, ctx.session.tenant, ctx.cache);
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
    sendFailure(res, err);
  }
}

module.exports = queryRoute;
