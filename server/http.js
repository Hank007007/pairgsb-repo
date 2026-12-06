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
 * Send a failure without leaking internals.
 *
 * Validation errors may describe the offending field, but driver and backend
 * errors are reduced to a generic message so compiled Cypher (or other
 * execution details) never reaches the client.
 */
function sendFailure(res, err) {
  if (err instanceof ValidationError) {
    sendError(res, err.status || 400, err.message);
    return;
  }

  const status = Number.isInteger(err && err.status) && err.status >= 400 && err.status <= 599
    ? err.status
    : 500;
  sendError(res, status, 'query execution failed');
}

module.exports = {
  readJson,
  sendJson,
  sendError,
  sendFailure,
};
