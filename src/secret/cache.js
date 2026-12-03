const DEFAULT_TTL_MS = 30_000;

export function createCache({ ttlMs = DEFAULT_TTL_MS, maxEntries = 10_000 } = {}) {
  const entries = new Map();

  function isFresh(entry, at) {
    return entry.expiresAt > at;
  }

  function prune(at) {
    for (const [key, entry] of entries) {
      if (!isFresh(entry, at)) entries.delete(key);
    }
    if (entries.size <= maxEntries) return;
    const overflow = entries.size - maxEntries;
    let removed = 0;
    for (const key of entries.keys()) {
      entries.delete(key);
      if (++removed >= overflow) break;
    }
  }

  return {
    get(key, at = Date.now()) {
      const entry = entries.get(key);
      if (!entry) return undefined;
      if (!isFresh(entry, at)) {
        entries.delete(key);
        return undefined;
      }
      return entry.value;
    },

    set(key, value, { at = Date.now(), ttlMs: overrideTtl = ttlMs, clientId = null } = {}) {
      entries.set(key, {
        value,
        clientId,
        expiresAt: at + overrideTtl,
        storedAt: at,
      });
      prune(at);
    },

    delete(key) {
      return entries.delete(key);
    },

    invalidateClient(clientId) {
      let removed = 0;
      for (const [key, entry] of entries) {
        if (entry.clientId === clientId) {
          entries.delete(key);
          removed += 1;
        }
      }
      return removed;
    },

    clear() {
      entries.clear();
    },

    get size() {
      return entries.size;
    },
  };
}
