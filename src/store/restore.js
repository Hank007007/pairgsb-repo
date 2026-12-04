import { computeDigest, digestOf } from '../codec/digest.js';
import {
  CheckpointError,
  reviveCheckpoint,
  assertNoForbiddenMembers
} from '../codec/revive.js';
import { CURRENT_FORMAT_VERSION, migrate } from '../migrate.js';
import { DEFAULT_LIMITS, enforceLimits } from './quota.js';

/**
 * Merge a checkpoint's configured limits over the defaults. Keys omitted by
 * the configuration keep their built-in default (restore-policy section 2.1).
 */
export function resolveLimits(config = {}) {
  return { ...DEFAULT_LIMITS, ...(config?.limits ?? {}) };
}

function parseDocument(body) {
  if (typeof body !== 'string') {
    return body;
  }
  try {
    return JSON.parse(body);
  } catch (cause) {
    throw new CheckpointError('checkpoint body is not valid JSON', { cause });
  }
}

/**
 * Restore a checkpoint following the ordered pipeline of
 * docs/restore-policy.md section 3:
 *
 *   1. parse the document if supplied as text
 *   2. enforce quotas over the stored tree
 *   3. validate structure and reject forbidden members (format spec 3.3)
 *   4. recompute and compare the digest over the stored tree
 *   5. migrate older format versions in memory
 *   6. revive tag nodes into runtime values
 *
 * Stages 2-4 operate on the tree as stored; migration never changes what was
 * checked or digested.
 *
 * @param {object|string} body parsed checkpoint body, or its JSON text
 * @param {object} options
 * @param {import('../registry.js').TagRegistry} options.registry tag registry
 * @param {object} [options.config] engine config (see config/hydratag.json)
 * @param {{ info: Function }} [options.logger] optional logger
 * @returns {{ value: unknown, report: object }}
 */
export function restoreCheckpoint(body, options = {}) {
  const { registry, config = {}, logger = { info() {} } } = options;
  if (!registry) {
    throw new TypeError('restoreCheckpoint requires a tag registry');
  }

  // Stage 1: parse.
  const parsed = parseDocument(body);
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new CheckpointError('checkpoint body must be a JSON object');
  }

  const limits = resolveLimits(config);
  logger.info('restore limits', limits);

  const hasRoot = Object.prototype.hasOwnProperty.call(parsed, 'root');
  const hasVariables = Object.prototype.hasOwnProperty.call(parsed, 'variables');
  if (!hasRoot && !hasVariables) {
    throw new CheckpointError('checkpoint body has no root or variables');
  }
  // The value tree as stored: current format uses `root`; v1 documents use
  // `variables` (an explicit v1 body may already carry `root`).
  const storedTree = hasRoot ? parsed.root : parsed.variables;

  // Stage 2: quotas over the whole stored tree, before any value is built.
  enforceLimits(storedTree, limits);

  // Stage 3: structure and forbidden members over the stored document.
  assertNoForbiddenMembers(parsed);

  // Stage 4: integrity over the tree as stored, before migration.
  const storedDigest = digestOf(parsed.digest);
  const digest = { stored: storedDigest, computed: null, ok: false };
  if (storedDigest !== null) {
    digest.computed = computeDigest(storedTree);
    digest.ok = digest.computed === storedDigest;
    if (!digest.ok) {
      throw new CheckpointError('checkpoint digest mismatch', {
        expected: storedDigest,
        actual: digest.computed
      });
    }
  }

  // Stage 5: migrate older format versions, ascending, in memory only.
  const storedVersion = Number.isInteger(parsed.formatVersion) ? parsed.formatVersion : 1;
  let working = parsed;
  let migrated = false;
  if (storedVersion < CURRENT_FORMAT_VERSION) {
    working = migrate(parsed, storedVersion);
    migrated = true;
  }
  const formatVersion = Number.isInteger(working.formatVersion)
    ? working.formatVersion
    : storedVersion;

  // Stage 6: revive tag nodes into runtime values.
  const { value } = reviveCheckpoint(working, registry, { migrated, formatVersion });

  return {
    value,
    report: {
      formatVersion,
      migrated,
      digest,
      limits
    }
  };
}
