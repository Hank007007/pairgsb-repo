import { appendFileSync, mkdirSync } from 'node:fs';
import { dirname } from 'node:path';

const REDACTED = '[redacted]';

const SENSITIVE_KEY = /secret|password|passwd|pepper|credential|api[_-]?key|token|value/i;
const SECRET_VALUE = /^sr_[a-z][a-z0-9]*_[a-z0-9]+(?:-[a-z0-9]+)*_[A-Za-z0-9]{16,}$/;

function redactValue(value) {
  if (Array.isArray(value)) return value.map((item) => redactValue(item));
  if (value !== null && typeof value === 'object') {
    const output = {};
    for (const [key, child] of Object.entries(value)) {
      output[key] = SENSITIVE_KEY.test(key) ? REDACTED : redactValue(child);
    }
    return output;
  }
  if (typeof value === 'string' && SECRET_VALUE.test(value)) return REDACTED;
  return value;
}

function redact(record) {
  return redactValue(record);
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
