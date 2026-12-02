/**
 * Router: control-plane registration and request dispatch.
 *
 * See docs/routing-spec.md for the routing contract.
 */

import { validatePattern } from './validate.js';
import { compilePattern } from './compile.js';
import { matchHost } from './host.js';
import { matchRoute } from './match.js';
import { CompileCache } from './cache.js';
import { RegistrationError } from './errors.js';

/**
 * @typedef {object} Registration
 * @property {string} tenant
 * @property {string} host
 * @property {string} method
 * @property {string} pattern
 * @property {Function} handler
 */

export class Router {
  /** @type {Array<object>} */
  #routes = [];

  /** @type {CompileCache} */
  #cache = new CompileCache();

  /** @returns {number} number of registered routes */
  get size() {
    return this.#routes.length;
  }

  /** @returns {object[]} a copy of the route table in registration order */
  get routes() {
    return this.#routes.slice();
  }

  /**
   * Register a route. Returns the route record that was added.
   *
   * @param {Registration} registration
   * @returns {object}
   */
  register({ tenant, host, method, pattern, handler } = {}) {
    if (typeof tenant !== 'string' || tenant.length === 0) {
      throw new RegistrationError('tenant must be a non-empty string');
    }
    if (typeof host !== 'string' || host.length === 0) {
      throw new RegistrationError('host must be a non-empty string');
    }
    if (typeof method !== 'string' || method.length === 0) {
      throw new RegistrationError('method must be a non-empty string');
    }
    if (typeof handler !== 'function') {
      throw new RegistrationError('handler must be a function');
    }

    const upperMethod = method.toUpperCase();

    if (process.env.NODE_ENV !== 'production' && !validatePattern(pattern)) {
      throw new RegistrationError(`invalid path pattern: ${String(pattern)}`);
    }

    const cached = this.#cache.get(upperMethod, pattern);
    let compiled;
    let effectiveHandler;

    if (cached) {
      compiled = cached.compiled;
      effectiveHandler = cached.handler;
    } else {
      try {
        compiled = compilePattern(pattern);
      } catch (error) {
        throw new RegistrationError(`cannot compile path pattern: ${error.message}`);
      }
      effectiveHandler = handler;
      this.#cache.set(upperMethod, pattern, { compiled, handler });
    }

    const route = Object.freeze({
      tenant,
      host,
      method: upperMethod,
      pattern,
      handler: effectiveHandler,
      compiled,
    });

    this.#routes.push(route);
    return route;
  }

  /**
   * Resolve a request to a route.
   *
   * @param {{ host: string, method: string, path: string }} request
   * @returns {{ handler: Function, params: Record<string, string>, route: object } | null}
   */
  dispatch(request) {
    if (!request || typeof request !== 'object') return null;
    return matchRoute(this.#routes, request);
  }

  /**
   * Host predicate used by the dispatch pipeline.
   *
   * @param {string} pattern
   * @param {string} host
   */
  static hostMatches(pattern, host) {
    return matchHost(pattern, host);
  }
}
