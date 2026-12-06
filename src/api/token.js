import { parseSecret } from '../secret/parse.js';
import { verifySecret } from '../secret/verify.js';
import { DEFAULT_OVERLAP_MS } from '../secret/rotate.js';

export const TOKEN_CACHE_TTL_MS = 5 * 60 * 1000;

function cacheKeyFor(store, clientId, parsed) {
  return `${clientId}:${store.digestOf(parsed.raw)}`;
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
  if (cache) store.attachCache(cache);

  const parsed = parseSecret(secret);
  if (!parsed) {
    if (audit) audit.record('token.rejected', { clientId, reason: 'format' });
    return { status: 401, body: { error: 'invalid_client' } };
  }

  const key = cacheKeyFor(store, clientId, parsed);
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
    if (
      result.ok &&
      result.version.status === 'retiring' &&
      result.version.rotatedAt != null
    ) {
      const remaining =
        result.version.rotatedAt + (overlapMs ?? DEFAULT_OVERLAP_MS) - now;
      ttlMs = Math.min(ttlMs, remaining);
    }
    cache.set(key, result.ok, {
      at: now,
      ttlMs,
      clientId,
    });
  }

  if (!result.ok) {
    if (audit) audit.record('token.rejected', { clientId, reason: result.reason });
    return { status: 401, body: { error: 'invalid_client' } };
  }

  return { status: 200, body: { active: true, versionId: result.version.id } };
}
