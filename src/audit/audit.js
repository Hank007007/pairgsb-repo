import { appendFileSync, mkdirSync } from 'node:fs';
import { dirname } from 'node:path';

const REDACTED = '[redacted]';

export { REDACTED };

function isSensitiveKey(key) {
  const lowered = key.toLowerCase();
  return ['secret', 'password', 'token', 'digest', 'key'].some((word) =>
    lowered.includes(word),
  );
}

function redact(record) {
  const output = {};
  for (const [key, value] of Object.entries(record)) {
    if (isSensitiveKey(key)) {
      output[key] = REDACTED;
    } else if (Array.isArray(value)) {
      output[key] = value.map((item) =>
        item && typeof item === 'object' ? redact(item) : item,
      );
    } else if (value && typeof value === 'object') {
      output[key] = redact(value);
    } else {
      output[key] = value;
    }
  }
  return output;
}

/**
 * Append-only audit sink. One JSON object per line.
 *
 * @param {object} options
 * @param {string} options.file  path of the audit file
 * @param {() => number} [options.now]
 */
export function createAuditLog({ file, now = Date.now } = {}) {
  if (!file) throw new Error('audit file path is required');
  mkdirSync(dirname(file), { recursive: true });

  return {
    file,

    record(action, detail = {}) {
      const entry = {
        ts: new Date(now()).toISOString(),
        action,
        ...redact(detail),
      };
      appendFileSync(file, `${JSON.stringify(entry)}\n`, 'utf8');
      return entry;
    },
  };
}
