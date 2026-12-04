import { CheckpointError } from './codec/revive.js';
import { Money, Instant, Duration, Blob } from './builtins.js';

const CORE_PREFIX = 'core.';

export class RegistryError extends Error {
  constructor(message, details = {}) {
    super(message);
    this.name = 'RegistryError';
    this.details = details;
  }
}

function hasReservedCorePrefix(name) {
  return name.toLowerCase().startsWith(CORE_PREFIX);
}

/**
 * Registry of tag names.
 *
 * Names are case sensitive and stored exactly as written (format spec 4.2).
 * The `core.` prefix is reserved for engine built-ins, which are installed
 * by `createRegistry` with `{ builtin: true }` and can never be replaced.
 */
export class TagRegistry {
  constructor() {
    this.tags = new Map();
    this.builtins = new Set();
  }

  /**
   * Register `Ctor` under `name`.
   *
   * @param {string} name tag name
   * @param {Function} Ctor constructor invoked during revive
   * @param {{ builtin?: boolean }} [options]
   */
  register(name, Ctor, options = {}) {
    if (typeof name !== 'string' || name.length === 0) {
      throw new TypeError('tag name must be a non-empty string');
    }
    if (typeof Ctor !== 'function') {
      throw new TypeError('tag constructor must be a function');
    }
    if (this.builtins.has(name)) {
      throw new RegistryError(`tag "${name}" is a built-in tag and cannot be replaced`, {
        tag: name,
        reason: 'builtin-immutable'
      });
    }

    if (!options.builtin && hasReservedCorePrefix(name)) {
      throw new RegistryError(
        `tag name "${name}" uses the reserved "core." prefix and cannot be registered by a third party`,
        { tag: name, reason: 'reserved-prefix' }
      );
    }

    this.tags.set(name, Ctor);
    if (options.builtin) {
      this.builtins.add(name);
    }
    return this;
  }

  /**
   * Resolve a tag name to its constructor.
   */
  resolve(name) {
    if (typeof name !== 'string') {
      throw new CheckpointError('tag name must be a string', { tag: name });
    }
    const Ctor = this.tags.get(name);
    if (!Ctor) {
      throw new CheckpointError(`unknown tag: ${name}`, { tag: name });
    }
    return Ctor;
  }

  has(name) {
    return typeof name === 'string' && this.tags.has(name);
  }

  names() {
    return [...this.tags.keys()];
  }
}

/**
 * A registry pre-populated with the tags shipped by the engine.
 */
export function createRegistry() {
  const registry = new TagRegistry();
  registry.register('core.money', Money, { builtin: true });
  registry.register('core.instant', Instant, { builtin: true });
  registry.register('core.duration', Duration, { builtin: true });
  registry.register('core.blob', Blob, { builtin: true });
  return registry;
}
