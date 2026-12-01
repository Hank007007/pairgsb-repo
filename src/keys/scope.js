'use strict';

const { GatewayError } = require('../errors');

const MAX_KEY_BYTES = 1024;
const CONTROL_CHARS = /[\u0000-\u001f\u007f]/;

function badArgument(message) {
  return new GatewayError('BAD_ARGUMENT', 400, message);
}

function stripClientTenant(text) {
  if (!text.startsWith('t:')) {
    return text;
  }

  const rest = text.slice(2);
  const sep = rest.indexOf(':');
  return sep > 0 ? rest.slice(sep + 1) : text;
}

function assertHashTag(text) {
  const opens = (text.match(/\{/g) || []).length;
  const closes = (text.match(/\}/g) || []).length;

  if (opens !== closes || opens > 1) {
    throw badArgument('key contains an invalid hash tag');
  }
  if (opens === 1) {
    const close = text.indexOf('}');
    if (text[0] !== '{' || close < 2) {
      throw badArgument('key contains an invalid hash tag');
    }
  }
}

function assertSafeKey(key) {
  if (typeof key !== 'string') {
    throw badArgument('key must be a string');
  }
  if (key.length === 0) {
    throw badArgument('key must not be empty');
  }
  if (Buffer.byteLength(key, 'utf8') > MAX_KEY_BYTES) {
    throw badArgument('key is too long');
  }
  if (CONTROL_CHARS.test(key)) {
    throw badArgument('key contains control characters');
  }

  if (key.startsWith('t:')) {
    const rest = key.slice(2);
    const sep = rest.indexOf(':');
    if (sep <= 0) {
      throw badArgument('key contains an invalid tenant segment');
    }
  }

  const userKey = stripClientTenant(key);
  if (userKey.length === 0) {
    throw badArgument('key must not be empty');
  }
  assertHashTag(userKey);

  return key;
}

function scopeKey(key, tenant) {
  assertSafeKey(key);

  const userKey = stripClientTenant(key);
  if (userKey[0] === '{') {
    const close = userKey.indexOf('}');
    return `{${tenant}:${userKey.slice(1, close)}}${userKey.slice(close + 1)}`;
  }

  return `t:${tenant}:${userKey}`;
}

function escapeGlobLiteral(value) {
  return String(value).replace(/([\\*?[\]\.])/g, '\\$1');
}

function scopePattern(pattern, tenant) {
  if (typeof pattern !== 'string' || pattern.length === 0) {
    throw badArgument('pattern must be a non-empty string');
  }
  if (CONTROL_CHARS.test(pattern)) {
    throw badArgument('pattern contains control characters');
  }

  const userPattern = stripClientTenant(pattern);
  if (userPattern.length === 0) {
    throw badArgument('pattern must be a non-empty string');
  }
  assertHashTag(userPattern);

  const prefix = escapeGlobLiteral(tenant);
  if (userPattern[0] === '{') {
    const close = userPattern.indexOf('}');
    return `{${prefix}:${userPattern.slice(1, close)}}${userPattern.slice(close + 1)}`;
  }

  return `t:${prefix}:${userPattern}`;
}

module.exports = {
  scopeKey,
  scopePattern,
  assertSafeKey,
};
