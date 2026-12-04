import { createHash } from 'node:crypto';

import { parseSecret } from '../secret/parse.js';
import { DEFAULT_OVERLAP_MS } from '../secret/rotate.js';
import { verifySecret } from '../secret/verify.js';

export const TOKEN_CACHE_TTL_MS = 5 * 60 * 1000;

function cacheKeyFor(clientId, secret) {
  const secretIdentity = createHash('sha256').update(secret, 'utf8').digest('hex');
  return `${clientId}:${secretIdentity}`;
}

/**
 * Token endpoint entry point. Resolves a presented client secret to an active
 * version, using the shared process cache in front of verification.
 *
 * @param {object} options
 * @param {object} options.store
 * @param {object} options.cache
 * @param {string} options.clientId
 * @param {string} options.secret
 * @param {number} [options.overlapMs]
 * @param {number} [options.now]
 * @param {object} [options.audit]
 * @returns {{ status: number, body: object }}
 */
export function handleToken({
  store,
  cache,
  clientId,
  secret,
  overlapMs,
  now = store.now(),
  audit = null,
}) {
  const parsed = parseSecret(secret);
  if (!parsed) {
    if (audit) audit.record('token.rejected', { clientId, reason: 'format' });
    return { status: 401, body: { error: 'invalid_client' } };
  }

  if (cache) store.bindCache?.(cache);

  const key = cacheKeyFor(clientId, secret);
  const cached = cache ? cache.get(key, now) : undefined;
  if (cached === true) {
    return { status: 200, body: { active: true } };
  }
  if (cached === false) {
    if (audit) audit.record('token.rejected', { clientId, reason: 'cached' });
    return { status: 401, body: { error: 'invalid_client' } };
  }

  const result = verifySecret({ store, secret, clientId, overlapMs, now });

  if (cache) {
    let ttlMs = TOKEN_CACHE_TTL_MS;
    if (result.ok && result.version.status === 'retiring') {
      const effectiveOverlapMs = overlapMs ?? DEFAULT_OVERLAP_MS;
      const windowEnd = result.version.rotatedAt + effectiveOverlapMs;
      ttlMs = Math.max(0, Math.min(ttlMs, windowEnd - now));
    }
    cache.set(key, result.ok, { at: now, ttlMs, clientId });
  }

  if (!result.ok) {
    if (audit) audit.record('token.rejected', { clientId, reason: result.reason });
    return { status: 401, body: { error: 'invalid_client' } };
  }

  return { status: 200, body: { active: true, versionId: result.version.id } };
}
