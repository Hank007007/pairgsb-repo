'use strict';

const { ValidationError } = require('../src/validate');

const MAX_BODY_BYTES = 1024 * 1024;

/**
 * Read and parse a JSON request body.
 */
function readJson(req) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    let size = 0;

    req.on('data', (chunk) => {
      size += chunk.length;
      if (size > MAX_BODY_BYTES) {
        reject(new ValidationError('request body is too large'));
        req.destroy();
        return;
      }
      chunks.push(chunk);
    });

    req.on('end', () => {
      const raw = Buffer.concat(chunks).toString('utf8');
      if (raw.trim() === '') {
        resolve({});
        return;
      }
      try {
        resolve(JSON.parse(raw));
      } catch {
        reject(new ValidationError('request body must be valid JSON'));
      }
    });

    req.on('error', reject);
  });
}

function sendJson(res, status, payload) {
  if (res.headersSent) {
    return;
  }
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    'content-type': 'application/json; charset=utf-8',
    'content-length': Buffer.byteLength(body),
  });
  res.end(body);
}

function sendError(res, status, message) {
  sendJson(res, status, { error: { message } });
}

/**
 * Send an error response for a failed request.
 *
 * Validation failures surface their descriptive message with HTTP 400.
 * Anything else (driver or backend failures) is reported with a generic
 * message so internals such as compiled Cypher never leak to the client.
 */
function sendFailure(res, err) {
  if (err instanceof ValidationError) {
    sendError(res, 400, err.message);
    return;
  }

  const status =
    err && Number.isInteger(err.status) && err.status >= 400 && err.status < 600 ? err.status : 500;
  sendError(res, status, 'internal error');
}

module.exports = {
  readJson,
  sendJson,
  sendError,
  sendFailure,
};
