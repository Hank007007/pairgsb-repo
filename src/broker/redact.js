import { createHash } from 'node:crypto';

/**
 * Placeholder substituted for any value deemed sensitive.
 */
export const REDACTED = '[REDACTED]';

/**
 * Semantic fragments that mark a field name as sensitive. Matching is
 * case-insensitive and fragment based (see docs/secret-broker.md 3.2):
 * compound names such as `apiKey`, `clientSecret` or `X-Auth-Token` match
 * because their normalized form contains one of these fragments.
 */
const SENSITIVE_FRAGMENTS = [
  'token',
  'secret',
  'password',
  'apikey',
  'authorization',
  'credential',
  'privatekey',
];

/**
 * Normalize a field name for matching: lower-case it and drop every
 * character that is not a letter or digit, so separators in names like
 * `X-Auth-Token` or `private_key` do not break the fragment match.
 *
 * @param {string} key
 * @returns {boolean}
 */
function normalizeFieldName(key) {
  return String(key).toLowerCase().replace(/[^a-z0-9]+/g, '');
}

/**
 * Returns true when `key` names a sensitive field.
 *
 * @param {string} key
 * @returns {boolean}
 */
function isSensitiveKey(key) {
  const normalized = normalizeFieldName(key);
  return SENSITIVE_FRAGMENTS.some((fragment) => normalized.includes(fragment));
}

/**
 * Produce a log-safe copy of `payload`.
 *
 * Objects and arrays (including objects nested inside arrays) are traversed
 * recursively at every depth. A field whose name matches a sensitive
 * fragment has its whole value replaced with {@link REDACTED}, regardless
 * of the value's type; every other value is copied through and recursed
 * into when it is a container. The input is never mutated, key sets and
 * array lengths are preserved.
 *
 * @param {unknown} payload
 * @returns {unknown}
 */
export function redact(payload) {
  if (Array.isArray(payload)) {
    return payload.map((item) => redact(item));
  }
  if (payload === null || typeof payload !== 'object') {
    return payload;
  }

  const out = {};
  for (const [key, value] of Object.entries(payload)) {
    out[key] = isSensitiveKey(key) ? REDACTED : redact(value);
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
