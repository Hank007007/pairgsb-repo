import { computeDigest, digestOf } from '../codec/digest.js';
import { CheckpointError, reviveCheckpoint } from '../codec/revive.js';
import { CURRENT_FORMAT_VERSION, migrate } from '../migrate.js';
import { check, DEFAULT_LIMITS } from './quota.js';

/**
 * Merge a checkpoint's configured limits over the defaults.
 */
export function resolveLimits(config = {}) {
  return { ...DEFAULT_LIMITS, ...(config.limits ?? {}) };
}

/**
 * Restore a checkpoint.
 *
 * @param {object|string} body parsed checkpoint body, or its JSON text
 * @param {object} options
 * @param {import('../registry.js').TagRegistry} options.registry tag registry
 * @param {object} [options.config] engine config (see config/hydratag.json)
 * @param {{ info: Function }} [options.logger] optional logger
 * @returns {{ value: unknown, report: object }}
 */
export function restoreCheckpoint(body, options = {}) {
  const { registry, logger = { info() {} } } = options;
  if (!registry) {
    throw new TypeError('restoreCheckpoint requires a tag registry');
  }

  const parsed = typeof body === 'string' ? JSON.parse(body) : body;
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new CheckpointError('checkpoint body must be an object');
  }

  const storedVersion = Number.isInteger(parsed.formatVersion) ? parsed.formatVersion : 1;
  const config = options.config ?? {};
  const targetVersion = Number.isInteger(config.formatVersion)
    ? config.formatVersion
    : CURRENT_FORMAT_VERSION;

  const limits = resolveLimits(config);
  logger.info('restore limits', limits);

  const storedTree = parsed.root ?? parsed.variables;
  const probe = { ...DEFAULT_LIMITS, maxDepth: 1 };
  check(storedTree, probe);

  const storedDigest = digestOf(parsed.digest);

  let working = parsed;
  let migrated = false;
  if (storedVersion < targetVersion) {
    working = migrate(parsed, storedVersion);
    migrated = true;
  }

  const { value, report } = reviveCheckpoint(working, registry, {
    migrated,
    formatVersion: targetVersion
  });

  if (storedDigest !== null && !report.digest.ok) {
    throw new CheckpointError('checkpoint digest mismatch', {
      expected: storedDigest,
      actual: report.digest.computed
    });
  }

  return { value, report: { ...report, limits } };
}

export { computeDigest };
