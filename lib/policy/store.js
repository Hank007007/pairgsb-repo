'use strict';

const { loadPolicy } = require('./load');

/**
 * Holds the active policy document and reloads it on demand. Reloading bumps
 * the active version so that cache keys derived from the previous version stop
 * matching.
 */
class PolicyStore {
  constructor(policyPath, keysDir, cache) {
    this.policyPath = policyPath;
    this.keysDir = keysDir;
    this.cache = cache;
    this.policy = loadPolicy(policyPath, keysDir);
  }

  get current() {
    return this.policy;
  }

  reload() {
    this.policy = loadPolicy(this.policyPath, this.keysDir);
    this.cache.clear();
    return this.policy;
  }

  bumpVersion() {
    this.policy = { ...this.policy, version: this.policy.version + 1 };
    return this.policy.version;
  }
}

module.exports = { PolicyStore };
