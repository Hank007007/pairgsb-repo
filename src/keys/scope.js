'use strict';

const MAX_KEY_BYTES = 1024;

function scopeKey(key, tenant) {
  const text = String(key);

  if (text.startsWith('t:')) {
    const rest = text.slice(2);
    const sep = rest.indexOf(':');
    if (sep > 0) {
      return text;
    }
  }

  return `t:${tenant}:${text}`;
}

function scopePattern(pattern, tenant) {
  if (typeof pattern !== 'string' || pattern.length === 0) {
    return pattern;
  }
  return `t:${tenant}:${pattern}`;
}

function assertSafeKey(key) {
  if (typeof key !== 'string') {
    throw new Error('key must be a string');
  }
  if (key.length === 0) {
    throw new Error('key must not be empty');
  }
  if (Buffer.byteLength(key, 'utf8') > MAX_KEY_BYTES) {
    throw new Error('key is too long');
  }
  if (/[\u0000-\u001f\u007f]/.test(key)) {
    throw new Error('key contains control characters');
  }

  const opens = (key.match(/\{/g) || []).length;
  const closes = (key.match(/\}/g) || []).length;

  if (opens !== closes || opens > 1) {
    throw new Error('key contains an invalid hash tag');
  }
  if (opens === 1) {
    const close = key.indexOf('}');
    if (key[0] !== '{' || close < 2) {
      throw new Error('key contains an invalid hash tag');
    }
  }

  if (key.startsWith('t:')) {
    const rest = key.slice(2);
    const sep = rest.indexOf(':');
    if (sep <= 0) {
      throw new Error('key contains an invalid tenant segment');
    }
  }

  return key;
}

module.exports = {
  scopeKey,
  scopePattern,
  assertSafeKey,
};
