// Demo HTTP server.
//
// Wires the authorization and token modules to node:http. This is a
// demonstration front end; authentication is a simplified session cookie.

import { createServer } from 'node:http';
import { handleAuthorize, handleConsentSubmission } from './authorize/handler.js';
import { redeem } from './token/redeem.js';
import { createSession, destroySession, getSession } from './sessions.js';
import { getClient } from './clients.js';
import { escapeHtml } from './authorize/page.js';

const SESSION_COOKIE = 'cg_session';
const DEFAULT_PORT = 3000;
const MAX_BODY_BYTES = 64 * 1024;

/**
 * @param {string|undefined} header
 * @returns {string|undefined}
 */
function readSessionId(header) {
  if (!header) {
    return undefined;
  }
  for (const part of header.split(';')) {
    const [name, ...rest] = part.trim().split('=');
    if (name === SESSION_COOKIE) {
      try {
        return decodeURIComponent(rest.join('='));
      } catch {
        return undefined;
      }
    }
  }
  return undefined;
}

/**
 * @param {import('node:http').IncomingMessage} req
 * @returns {Promise<string>}
 */
function readBody(req) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    let size = 0;
    req.on('data', (chunk) => {
      size += chunk.length;
      if (size > MAX_BODY_BYTES) {
        reject(new Error('request body too large'));
        req.destroy();
        return;
      }
      chunks.push(chunk);
    });
    req.on('end', () => resolve(Buffer.concat(chunks).toString('utf8')));
    req.on('error', reject);
  });
}

/**
 * @param {import('node:http').ServerResponse} res
 * @param {{ status: number, headers: Record<string,string>, body: string }} result
 */
function send(res, result) {
  res.writeHead(result.status, result.headers);
  res.end(result.body);
}

/**
 * @param {import('node:http').ServerResponse} res
 * @param {string} location
 * @param {string} [cookie]
 */
function redirect(res, location, cookie) {
  const headers = { location, 'cache-control': 'no-store' };
  if (cookie) {
    headers['set-cookie'] = cookie;
  }
  res.writeHead(302, headers);
  res.end();
}

/**
 * @param {import('node:http').IncomingMessage} req
 * @param {import('node:http').ServerResponse} res
 */
async function route(req, res) {
  const url = new URL(req.url ?? '/', `http://${req.headers.host ?? '127.0.0.1'}`);
  const sessionId = readSessionId(req.headers.cookie);
  const session = getSession(sessionId);

  if (req.method === 'GET' && url.pathname === '/health') {
    send(res, {
      status: 200,
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ status: 'ok' }),
    });
    return;
  }

  if (req.method === 'GET' && url.pathname === '/login') {
    const user = url.searchParams.get('user');
    if (!user) {
      send(res, {
        status: 400,
        headers: { 'content-type': 'text/plain; charset=utf-8' },
        body: 'Missing user\n',
      });
      return;
    }
    const created = createSession(user);
    const returnTo = url.searchParams.get('return_to');
    const safeReturn = returnTo && returnTo.startsWith('/') && !returnTo.startsWith('//')
      ? returnTo
      : '/';
    const cookie = `${SESSION_COOKIE}=${encodeURIComponent(created.id)}; HttpOnly; Path=/; SameSite=Lax`;
    redirect(res, safeReturn, cookie);
    return;
  }

  if (req.method === 'GET' && url.pathname === '/logout') {
    if (session) {
      destroySession(session.id);
    }
    redirect(res, '/', `${SESSION_COOKIE}=; HttpOnly; Path=/; Max-Age=0`);
    return;
  }

  if (req.method === 'GET' && url.pathname === '/') {
    const clients = ['demo-public', 'demo-confidential']
      .map((id) => getClient(id))
      .filter(Boolean)
      .map((client) => `<li><code>${escapeHtml(client.client_id)}</code> — ${escapeHtml(client.redirect_uris.join(', '))}</li>`)
      .join('');
    const who = session ? `signed in as <strong>${escapeHtml(session.user_id)}</strong>` : 'not signed in';
    send(res, {
      status: 200,
      headers: { 'content-type': 'text/html; charset=utf-8' },
      body: `<!doctype html><meta charset="utf-8"><h1>consentgate</h1><p>${who}</p><ul>${clients}</ul>`,
    });
    return;
  }

  if (req.method === 'GET' && url.pathname === '/authorize') {
    const result = handleAuthorize(url.searchParams, {
      sessionId,
      currentLocation: url.toString(),
    });
    send(res, result);
    return;
  }

  if (req.method === 'POST' && url.pathname === '/authorize/consent') {
    let body;
    try {
      body = await readBody(req);
    } catch {
      send(res, {
        status: 413,
        headers: { 'content-type': 'text/plain; charset=utf-8' },
        body: 'Request body too large\n',
      });
      return;
    }
    const form = new URLSearchParams(body);
    send(res, handleConsentSubmission(form, { sessionId, currentLocation: url.toString() }));
    return;
  }

  if (req.method === 'POST' && url.pathname === '/token') {
    let body;
    try {
      body = await readBody(req);
    } catch {
      send(res, {
        status: 413,
        headers: { 'content-type': 'text/plain; charset=utf-8' },
        body: 'Request body too large\n',
      });
      return;
    }
    const form = new URLSearchParams(body);
    const result = redeem({
      grant_type: form.get('grant_type') ?? undefined,
      code: form.get('code') ?? undefined,
      client_id: form.get('client_id') ?? undefined,
      redirect_uri: form.get('redirect_uri') ?? undefined,
      code_verifier: form.get('code_verifier') ?? undefined,
    });
    send(res, {
      status: result.status,
      headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
      body: JSON.stringify(result.body),
    });
    return;
  }

  send(res, {
    status: 404,
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ error: 'not_found' }),
  });
}

/**
 * Create the HTTP server without binding it.
 *
 * @returns {import('node:http').Server}
 */
export function createAppServer() {
  return createServer((req, res) => {
    route(req, res).catch((error) => {
      if (!res.headersSent) {
        send(res, {
          status: 500,
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ error: 'server_error' }),
        });
      }
      console.error(error);
    });
  });
}

const port = Number.parseInt(process.env.PORT ?? '', 10) || DEFAULT_PORT;

if (process.argv[1] && import.meta.url === new URL(`file://${process.argv[1].replaceAll('\\', '/')}`).href) {
  createAppServer().listen(port, '127.0.0.1', () => {
    console.log(`consentgate listening on http://127.0.0.1:${port}`);
  });
}
