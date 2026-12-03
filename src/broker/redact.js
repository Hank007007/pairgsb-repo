import { createHash } from 'node:crypto';

/**
 * Placeholder substituted for any value deemed sensitive.
 */
export const REDACTED = '[REDACTED]';

/**
 * Field names treated as sensitive.
 */
const SENSITIVE_FIELDS = new Set([
  'token',
  'secret',
  'password',
  'apikey',
  'credential',
  'authorization',
]);

/**
 * Returns true when `key` names a sensitive field.
 *
 * @param {string} key
 * @returns {boolean}
 */
function isSensitiveKey(key) {
  return SENSITIVE_FIELDS.has(String(key));
}

/**
 * Produce a log-safe copy of `payload`.
 *
 * For every own enumerable property of `payload` whose name is sensitive the
 * value is replaced with {@link REDACTED}; all other properties are copied
 * through unchanged.
 *
 * @param {unknown} payload
 * @returns {unknown}
 */
export function redact(payload) {
  if (payload === null || typeof payload !== 'object') {
    return payload;
  }

  const out = {};
  for (const [key, value] of Object.entries(payload)) {
    out[key] = isSensitiveKey(key) ? REDACTED : value;
  }
  return out;
}

/**
 * Stable short fingerprint of a secret value, used when correlating log lines
 * without emitting the value itself.
 *
 * @param {string} value
 * @returns {string}
 */
export function fingerprint(value) {
  return createHash('sha256').update(String(value)).digest('hex').slice(0, 12);
}
