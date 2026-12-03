import { CheckpointError } from './codec/revive.js';
import { Money, Instant, Duration, Blob } from './builtins.js';

/**
 * Registry of tag names.
 *
 * A tag name is looked up as a lower-cased key. Engine-provided tags are
 * installed at start-up with `{ builtin: true }`; third-party modules add
 * their own tags with `register`.
 */
export class TagRegistry {
  constructor() {
    this.tags = new Map();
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
    this.tags.set(name.toLowerCase(), Ctor);
    return this;
  }

  /**
   * Resolve a tag name to its constructor.
   */
  resolve(name) {
    if (typeof name !== 'string') {
      throw new CheckpointError('tag name must be a string', { tag: name });
    }
    const Ctor = this.tags.get(name.toLowerCase());
    if (!Ctor) {
      throw new CheckpointError(`unknown tag: ${name}`, { tag: name });
    }
    return Ctor;
  }

  has(name) {
    return typeof name === 'string' && this.tags.has(name.toLowerCase());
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
