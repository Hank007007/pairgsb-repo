import { SecretCache, cacheKey, DEFAULT_TTL_SECONDS } from './cache.js';
import { redact } from './redact.js';
import { HttpTransport, BrokerUnavailableError } from '../transport/http.js';

/**
 * Tenant-scoped secret fetching client.
 *
 * Fetches named secrets from the secret broker, keeps them in an in-process
 * cache mirrored to disk, and writes an audit log line for every broker fetch.
 */
export class SecretClient {
  /**
   * @param {object} options
   * @param {string} options.baseUrl broker origin
   * @param {string} options.tenant tenant this client belongs to
   * @param {string} [options.token] initial token used for signing
   * @param {() => (string|Promise<string>)} [options.refreshToken] token refresh hook
   * @param {SecretCache} [options.cache] cache instance
   * @param {number} [options.ttl] fallback ttl in seconds
   * @param {string|null} [options.fallbackPath] on-disk mirror path
   * @param {typeof fetch} [options.fetchImpl]
   * @param {number} [options.timeoutMs]
   * @param {(line: object) => void} [options.logger] audit log sink
   */
  constructor({
    baseUrl,
    tenant,
    token,
    refreshToken,
    cache,
    ttl = DEFAULT_TTL_SECONDS,
    fallbackPath,
    fetchImpl,
    timeoutMs,
    logger = () => {},
  } = {}) {
    if (typeof tenant !== 'string' || tenant.length === 0) {
      throw new TypeError('tenant is required');
    }
    this.tenant = tenant;
    this.logger = logger;
    this.token = token;
    this.refreshTokenHook = refreshToken;

    this.cache =
      cache ??
      new SecretCache({
        ttl,
        ...(fallbackPath === undefined ? {} : { fallbackPath }),
      });

    const tokenProvider = () => this.token;
    const refresh = async () => {
      if (typeof this.refreshTokenHook !== 'function') {
        return this.token;
      }
      this.token = await this.refreshTokenHook();
      this.logger({ event: 'auth.token_refreshed' });
      return this.token;
    };

    this.transport = new HttpTransport({
      baseUrl,
      tokenProvider,
      refreshToken: refresh,
      fetchImpl,
      timeoutMs,
      logger: (line) => this.logger(redact(line)),
    });
  }

  /**
   * Return the value of a secret, using the cache when possible.
   *
   * @param {string} name
   * @returns {Promise<string>}
   */
  async get(name) {
    const key = cacheKey(this.tenant, name);
    const cached = this.cache.get(key);
    if (cached !== undefined) {
      return cached;
    }

    try {
      const secret = await this.fetchSecret(name);
      await this.cache.set(key, secret);
      return secret.value;
    } catch (error) {
      if (error instanceof BrokerUnavailableError) {
        const fallback = await this.cache.readFallback(key);
        if (fallback !== undefined) {
          this.audit({ event: 'secret.fallback', name, source: 'disk' });
          return fallback;
        }
      }
      throw error;
    }
  }

  /**
   * Replace a locally cached secret with the broker's current version.
   *
   * @param {string} name
   * @returns {Promise<string>}
   */
  async rotate(name) {
    const secret = await this.fetchSecret(name);
    const key = cacheKey(this.tenant, name);
    await this.cache.set(key, secret);
    return secret.value;
  }

  /**
   * Fetch one secret from the broker and audit the exchange.
   *
   * @param {string} name
   * @returns {Promise<{value: string, ttl?: number, version?: string}>}
   */
  async fetchSecret(name) {
    const path = HttpTransport.secretPath(this.tenant, name);
    const body = await this.transport.request({ method: 'GET', path });
    const secret = normalizeSecret(body);
    this.audit({ event: 'secret.fetch', name, secret });
    return secret;
  }

  /**
   * Emit a redacted audit log line.
   *
   * @param {object} line
   */
  audit(line) {
    this.logger(redact(line));
  }
}

/**
 * Accept either `{secret: {...}}` or a bare secret payload.
 *
 * @param {unknown} body
 * @returns {{value: string, ttl?: number, version?: string}}
 */
function normalizeSecret(body) {
  const payload =
    body && typeof body === 'object' && body.secret && typeof body.secret === 'object'
      ? body.secret
      : body;
  if (!payload || typeof payload !== 'object' || typeof payload.value !== 'string') {
    throw new Error('broker returned an invalid secret payload');
  }
  const secret = { value: payload.value };
  if (payload.ttl !== undefined) {
    secret.ttl = payload.ttl;
  }
  if (payload.version !== undefined) {
    secret.version = payload.version;
  }
  return secret;
}
