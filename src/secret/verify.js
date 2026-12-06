import { parseSecret } from './parse.js';
import { DEFAULT_OVERLAP_MS, expireRetiring } from './rotate.js';

export { DEFAULT_OVERLAP_MS };

/**
 * Verify a presented client secret against the versions stored for a client.
 *
 * @param {object} options
 * @param {object} options.store
 * @param {string} options.secret   the secret exactly as presented by the caller
 * @param {string} options.clientId
 * @param {number} [options.overlapMs]
 * @param {number} [options.now]
 * @returns {{ ok: boolean, version?: object, reason?: string }}
 */
export function verifySecret({
  store,
  secret,
  clientId,
  overlapMs = DEFAULT_OVERLAP_MS,
  now = store.now(),
}) {
  const parsed = parseSecret(secret);
  if (!parsed) return { ok: false, reason: 'format' };

  const client = store.getClient(clientId);
  if (!client) return { ok: false, reason: 'unknown-client' };
  if (client.status !== 'active') return { ok: false, reason: 'client-revoked' };

  const candidates = store
    .findVersionsByLookup(parsed.lookup)
    .filter((version) => version.clientId === clientId);
  if (candidates.length === 0) return { ok: false, reason: 'unknown-version' };

  expireRetiring(client, now, overlapMs);

  const presented = store.digestOf(secret);

  for (const version of candidates) {
    if (version.status !== 'active' && version.status !== 'retiring') continue;
    if (!store.compareDigest(version.digest, presented)) continue;
    return { ok: true, version };
  }

  return { ok: false, reason: 'mismatch' };
}
