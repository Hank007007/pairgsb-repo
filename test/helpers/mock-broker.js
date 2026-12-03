import http from 'node:http';

/**
 * Start an HTTP server that answers broker requests according to a route table.
 *
 * @param {object} options
 * @param {(req: http.IncomingMessage, body: string) => {status?: number, body?: unknown}} options.handler
 * @returns {Promise<{url: string, requests: Array<{method: string, path: string, headers: object, body: string}>, close: () => Promise<void>}>}
 */
export async function startBroker({ handler }) {
  const requests = [];
  const server = http.createServer((req, res) => {
    let body = '';
    req.on('data', (chunk) => {
      body += chunk;
    });
    req.on('end', () => {
      requests.push({ method: req.method, path: req.url, headers: req.headers, body });
      const result = handler(req, body) ?? {};
      const status = result.status ?? 200;
      const payload = result.body === undefined ? {} : result.body;
      res.writeHead(status, { 'content-type': 'application/json' });
      res.end(JSON.stringify(payload));
    });
  });

  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address();

  return {
    url: `http://127.0.0.1:${port}`,
    requests,
    close: () =>
      new Promise((resolve, reject) => {
        server.close((error) => (error ? reject(error) : resolve()));
      }),
  };
}

/**
 * A route table helper: maps `METHOD /path` to a fixed response.
 *
 * @param {Record<string, {status?: number, body?: unknown}>} routes
 */
export function staticRoutes(routes) {
  return (req) => {
    const key = `${req.method} ${req.url}`;
    if (Object.hasOwn(routes, key)) {
      return routes[key];
    }
    return { status: 404, body: { error: 'not_found' } };
  };
}
