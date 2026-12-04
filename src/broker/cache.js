import { promises as fs } from 'node:fs';
import path from 'node:path';
import os from 'node:os';

/**
 * TTL (seconds) used when a cache or a secret does not carry its own value.
 */
export const DEFAULT_TTL_SECONDS = 300;

/**
 * Build the in-memory cache key for a tenant/secret pair.
 *
 * The unit separator keeps tenant and name unambiguous even when either part
 * contains a colon.
 *
 * @param {string} tenant
 * @param {string} name
 * @returns {string}
 */
export function cacheKey(tenant, name) {
  return `${tenant}\u0000${name}`;
}

/**
 * Default on-disk fallback location. Deployments may override it explicitly.
 *
 * @returns {string}
 */
export function defaultFallbackPath() {
  if (process.env.KEYCASK_FALLBACK_PATH) {
    return process.env.KEYCASK_FALLBACK_PATH;
  }
  return path.join(os.homedir(), '.keycask', 'fallback-secrets.json');
}

/**
 * In-process cache with an optional on-disk mirror used when the broker is
 * unavailable.
 */
export class SecretCache {
  /**
   * @param {object} [options]
   * @param {number} [options.ttl] default lifetime in seconds
   * @param {string|null} [options.fallbackPath] on-disk mirror path; null disables it
   */
  constructor({ ttl = DEFAULT_TTL_SECONDS, fallbackPath = defaultFallbackPath() } = {}) {
    this.ttl = ttl;
    this.fallbackPath = fallbackPath;
    /** @type {Map<string, {value: string, version: string, ttl: number, fetchedAt: number}>} */
    this.entries = new Map();
    this.fallbackEntries = null;
  }

  /**
   * Look up a cached value.
   *
   * @param {string} key
   * @param {number} [now]
   * @returns {string|undefined}
   */
  get(key, now = Date.now()) {
    const entry = this.entries.get(key);
    if (!entry) {
      return undefined;
    }
    if (this.isExpired(entry, now)) {
      return undefined;
    }
    return entry.value;
  }

  /**
   * Effective lifetime in seconds for an entry. The ttl the broker attached
   * to that entry wins; the client-wide default applies only when the entry
   * carries no ttl of its own (docs/secret-broker.md 4.1, design 3.2).
   *
   * @param {{ttl?: number}} entry
   * @returns {number}
   */
  effectiveTtlSeconds(entry) {
    return typeof entry.ttl === 'number' ? entry.ttl : this.ttl;
  }

  /**
   * Whether an entry has outlived its own ttl (falling back to the
   * client-wide ttl when the entry has none).
   *
   * @param {{ttl?: number, fetchedAt: number}} entry
   * @param {number} now
   * @returns {boolean}
   */
  isExpired(entry, now) {
    return now - entry.fetchedAt >= this.effectiveTtlSeconds(entry) * 1000;
  }

  /**
   * Store a secret returned by the broker.
   *
   * @param {string} key
   * @param {{value: string, ttl?: number, version?: string}} secret
   * @param {number} [now]
   * @returns {Promise<object>} the stored entry
   */
  async set(key, secret, now = Date.now()) {
    const entry = {
      value: secret.value,
      version: secret.version,
      ttl: secret.ttl,
      fetchedAt: now,
    };
    this.entries.set(key, entry);
    await this.persist();
    return entry;
  }

  /**
   * Drop an entry from the in-memory cache.
   *
   * @param {string} key
   * @returns {boolean}
   */
  delete(key) {
    return this.entries.delete(key);
  }

  /**
   * Mirror the in-memory entries to disk. The file is created readable only by
   * the current user.
   *
   * @returns {Promise<void>}
   */
  async persist() {
    if (!this.fallbackPath) {
      return;
    }
    const dir = path.dirname(this.fallbackPath);
    await fs.mkdir(dir, { recursive: true, mode: 0o700 });
    const payload = JSON.stringify({
      version: 1,
      entries: Object.fromEntries(this.entries),
    });
    await fs.writeFile(this.fallbackPath, payload, { mode: 0o600 });
    try {
      await fs.chmod(this.fallbackPath, 0o600);
    } catch {
      // Some platforms do not support permission bits; the mode passed to
      // writeFile is the best effort there.
    }
  }

  /**
   * Load the on-disk mirror once. Missing or corrupt files are treated as an
   * empty mirror.
   *
   * @returns {Promise<Map<string, object>>}
   */
  async loadFallback() {
    if (this.fallbackEntries) {
      return this.fallbackEntries;
    }
    const loaded = new Map();
    if (this.fallbackPath) {
      try {
        const raw = await fs.readFile(this.fallbackPath, 'utf8');
        const parsed = JSON.parse(raw);
        if (parsed && typeof parsed.entries === 'object' && parsed.entries !== null) {
          for (const [key, entry] of Object.entries(parsed.entries)) {
            loaded.set(key, entry);
          }
        }
      } catch {
        // No usable mirror on disk.
      }
    }
    this.fallbackEntries = loaded;
    return loaded;
  }

  /**
   * Read a value from the on-disk mirror and promote it into memory.
   *
   * @param {string} key
   * @param {number} [now]
   * @returns {Promise<string|undefined>}
   */
  async readFallback(key, now = Date.now()) {
    const entries = await this.loadFallback();
    const entry = entries.get(key);
    if (!entry) {
      return undefined;
    }
    if (this.isExpired(entry, now)) {
      return undefined;
    }
    this.entries.set(key, entry);
    return entry.value;
  }
}
