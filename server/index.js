'use strict';

const http = require('node:http');

const { createCache } = require('./cache');
const { getSession } = require('./session');
const { createNullDriver } = require('./driver');
const { sendError } = require('./http');
const queryRoute = require('./routes/query');
const batchRoute = require('./routes/batch');

const ROUTES = new Map([
  ['/query', queryRoute],
  ['/batch', batchRoute],
]);

/**
 * Create the gateway HTTP application.
 *
 * options.cache  - compiled-query cache (defaults to a fresh in-memory cache)
 * options.driver - object exposing run(cypher, params) (defaults to the null driver)
 */
function createApp(options = {}) {
  const cache = options.cache || createCache();
  const driver = options.driver || createNullDriver();

  const server = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://localhost');
    const route = ROUTES.get(url.pathname);

    if (!route) {
      sendError(res, 404, 'not found');
      return;
    }

    if (req.method !== 'POST') {
      sendError(res, 405, 'method not allowed');
      return;
    }

    const session = getSession(req);
    if (!session) {
      sendError(res, 401, 'authentication required');
      return;
    }

    Promise.resolve(route(req, res, { session, cache, driver })).catch(() => {
      sendError(res, 500, 'internal error');
    });
  });

  return {
    server,
    cache,
    driver,
    listen(port, host, callback) {
      return server.listen(port, host, callback);
    },
    close() {
      return new Promise((resolve) => server.close(resolve));
    },
  };
}

if (require.main === module) {
  const port = Number(process.env.PORT || 8787);
  const app = createApp();
  app.listen(port, () => {
    console.log(`labelweave-cypher listening on http://localhost:${port}`);
  });
}

module.exports = {
  createApp,
};
