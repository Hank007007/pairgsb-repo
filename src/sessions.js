// In-memory session registry.
//
// A session maps an opaque cookie value to an authenticated user. The
// authorization endpoint treats "session exists and is unexpired" as the
// authenticated state for prompt=none and consent decisions.

import { randomUUID } from 'node:crypto';

const DEFAULT_TTL_MS = 30 * 60 * 1000;

const sessions = new Map();

/**
 * @typedef {Object} Session
 * @property {string} id
 * @property {string} user_id
 * @property {number} created_at
 * @property {number} expires_at
 */

/**
 * @param {string} userId
 * @param {{ ttlMs?: number }} [options]
 * @returns {Session}
 */
export function createSession(userId, options = {}) {
  if (typeof userId !== 'string' || userId.length === 0) {
    throw new TypeError('userId is required');
  }
  const ttlMs = Number.isFinite(options.ttlMs) ? options.ttlMs : DEFAULT_TTL_MS;
  const now = Date.now();
  const session = {
    id: randomUUID().replace(/-/g, ''),
    user_id: userId,
    created_at: now,
    expires_at: now + ttlMs,
  };
  sessions.set(session.id, session);
  return session;
}

/**
 * @param {string|undefined|null} sessionId
 * @returns {Session|undefined}
 */
export function getSession(sessionId) {
  if (typeof sessionId !== 'string' || sessionId.length === 0) {
    return undefined;
  }
  const session = sessions.get(sessionId);
  if (!session) {
    return undefined;
  }
  if (session.expires_at <= Date.now()) {
    sessions.delete(session.id);
    return undefined;
  }
  return session;
}

export function destroySession(sessionId) {
  return sessions.delete(sessionId);
}

export function clearSessions() {
  sessions.clear();
}
