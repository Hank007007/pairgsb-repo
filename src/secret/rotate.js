export const DEFAULT_OVERLAP_MS = 10 * 60 * 1000;

export function assertClientActive(client) {
  if (!client) {
    const error = new Error('unknown client');
    error.code = 'unknown_client';
    throw error;
  }
  if (client.status !== 'active') {
    const error = new Error(`client ${client.id} is ${client.status}`);
    error.code = 'client_not_active';
    throw error;
  }
  return client;
}

export function expireRetiring(client, now, overlapMs = DEFAULT_OVERLAP_MS) {
  for (const version of client.versions) {
    if (version.status !== 'retiring') continue;
    const rotatedAt = version.rotatedAt ?? client.createdAt;
    if (now - rotatedAt >= overlapMs) {
      version.status = 'expired';
    }
  }
}

/**
 * Rotate a client's secret. The new secret is returned exactly once and is
 * usable as soon as rotation completes. The previously active version enters
 * its overlap window.
 *
 * @param {object} options
 * @param {object} options.store
 * @param {string} options.clientId
 * @param {number} [options.now]
 * @param {object} [options.audit]
 * @returns {{ secret: string, version: object, client: object }}
 */
export function rotate({ store, clientId, now = store.now(), audit = null }) {
  const client = store.getClient(clientId);
  assertClientActive(client);

  const retired = client.versions.filter((version) => version.status === 'active');
  for (const version of retired) {
    version.status = 'retiring';
    version.rotatedAt = now;
  }

  const issued = store.issueSecret(clientId);
  store.cache?.invalidateClient?.(clientId);

  if (audit) {
    audit.record('secret.rotate', {
      clientId,
      newSecret: issued.secret,
      versions: client.versions.map((version) => ({
        id: version.id,
        status: version.status,
        value: version.id === issued.version.id ? issued.secret : null,
      })),
    });
  }

  return { secret: issued.secret, version: issued.version, client };
}
