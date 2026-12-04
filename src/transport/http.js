import { createHash, createHmac } from 'node:crypto';

/**
 * Raised when the broker cannot be reached or answers with a server error.
 */
export class BrokerUnavailableError extends Error {
  constructor(message, options) {
    super(message, options);
    this.name = 'BrokerUnavailableError';
  }
}

/**
 * Raised when the broker rejects the client's credentials.
 */
export class AuthenticationError extends Error {
  constructor(message, options) {
    super(message, options);
    this.name = 'AuthenticationError';
  }
}

/**
 * Minimal JSON-over-HTTP transport for the secret broker.
 *
 * The transport owns request signing, timeouts and the single retry that
 * follows an authentication failure from the broker.
 */
export class HttpTransport {
  /**
   * @param {object} options
   * @param {string} options.baseUrl broker origin, without trailing slash
   * @param {() => string} options.tokenProvider returns the token in use
   * @param {() => (string|Promise<string>)} [options.refreshToken] obtains a new token
   * @param {typeof fetch} [options.fetchImpl]
   * @param {number} [options.timeoutMs]
   * @param {(line: object) => void} [options.logger]
   */
  constructor({
    baseUrl,
    tokenProvider,
    refreshToken,
    fetchImpl = globalThis.fetch,
    timeoutMs = 5000,
    logger = () => {},
  }) {
    if (typeof baseUrl !== 'string' || baseUrl.length === 0) {
      throw new TypeError('baseUrl is required');
    }
    if (typeof tokenProvider !== 'function') {
      throw new TypeError('tokenProvider is required');
    }
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.tokenProvider = tokenProvider;
    this.refreshToken = refreshToken;
    this.fetchImpl = fetchImpl;
    this.timeoutMs = timeoutMs;
    this.logger = logger;
  }

  /**
   * Build the path for a tenant/secret pair.
   *
   * @param {string} tenant
   * @param {string} name
   * @returns {string}
   */
  static secretPath(tenant, name) {
    return `/v1/tenants/${encodeURIComponent(tenant)}/secrets/${encodeURIComponent(name)}`;
  }

  /**
   * Compute signed headers for one request. The signature covers the method,
   * the path and the timestamp, keyed by the token in use at call time.
   *
   * @param {string} method
   * @param {string} path
   * @returns {Record<string, string>}
   */
  sign(method, path) {
    const token = this.tokenProvider();
    const timestamp = String(Date.now());
    const key = createHash('sha256').update(token).digest();
    const signature = createHmac('sha256', key)
      .update(`${method}\n${path}\n${timestamp}`)
      .digest('hex');
    return {
      accept: 'application/json',
      'content-type': 'application/json',
      authorization: `Bearer ${token}`,
      'x-keycask-token': token,
      'x-keycask-timestamp': timestamp,
      'x-keycask-signature': signature,
    };
  }

  /**
   * Send one signed request and parse its JSON body.
   *
   * @param {string} method
   * @param {string} path
   * @param {Record<string, string>} headers
   * @returns {Promise<{status: number, body: unknown}>}
   */
  async send(method, path, headers) {
    let response;
    try {
      response = await this.fetchImpl(`${this.baseUrl}${path}`, {
        method,
        headers,
        signal: AbortSignal.timeout(this.timeoutMs),
      });
    } catch (cause) {
      throw new BrokerUnavailableError(`broker request failed: ${method} ${path}`, { cause });
    }

    const text = await response.text();
    let body = null;
    if (text.length > 0) {
      try {
        body = JSON.parse(text);
      } catch (cause) {
        throw new BrokerUnavailableError(`broker returned malformed JSON: ${method} ${path}`, {
          cause,
        });
      }
    }

    if (response.status >= 500) {
      throw new BrokerUnavailableError(`broker returned ${response.status}: ${method} ${path}`);
    }
    return { status: response.status, body };
  }

  /**
   * Execute a request, retrying once with fresh credentials if the broker
   * answers 401.
   *
   * @param {{method?: string, path: string}} request
   * @returns {Promise<unknown>} parsed response body
   */
  async request({ method = 'GET', path }) {
    let headers = this.sign(method, path);
    this.logger({ event: 'broker.request', method, path });
    let result = await this.send(method, path, headers);

    if (result.status === 401) {
      this.logger({ event: 'auth.retry', path, retriedOnce: true });
      if (typeof this.refreshToken !== 'function') {
        throw new AuthenticationError(`broker rejected credentials for ${path}`);
      }
      try {
        await this.refreshToken();
      } catch (cause) {
        throw new AuthenticationError(`token refresh failed for ${path}`, { cause });
      }
      // Rebuild the whole request from the current token: re-sign with the
      // new token and a fresh timestamp. Reusing the first attempt's headers
      // would replay the stale Authorization and signature (spec 5.2, design 4.2).
      headers = this.sign(method, path);
      result = await this.send(method, path, headers);
    }

    if (result.status === 401) {
      throw new AuthenticationError(`broker rejected refreshed credentials for ${path}`);
    }
    if (result.status === 404) {
      const notFound = new Error(`secret not found: ${path}`);
      notFound.code = 'SECRET_NOT_FOUND';
      throw notFound;
    }
    if (result.status < 200 || result.status >= 300) {
      throw new BrokerUnavailableError(`unexpected broker status ${result.status}: ${path}`);
    }
    return result.body;
  }
}
