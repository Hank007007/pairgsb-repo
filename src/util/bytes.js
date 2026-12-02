import { createHash, randomBytes, timingSafeEqual } from 'node:crypto';

export function randomId(bytes = 16) {
  return randomBytes(bytes).toString('hex');
}

export function b64u(buffer) {
  return Buffer.from(buffer).toString('base64url');
}

export function unb64u(text) {
  return Buffer.from(text, 'base64url');
}

export function sha256(buffer) {
  return createHash('sha256').update(buffer).digest();
}

export function safeEqual(a, b) {
  const left = Buffer.from(a);
  const right = Buffer.from(b);
  if (left.length !== right.length) return false;
  return timingSafeEqual(left, right);
}

export function isNonEmptyString(value) {
  return typeof value === 'string' && value.trim().length > 0;
}

export function toBuffer(value, label = 'value') {
  if (Buffer.isBuffer(value)) return value;
  if (value instanceof Uint8Array) return Buffer.from(value);
  if (typeof value === 'string') return Buffer.from(value, 'utf8');
  throw new TypeError(`${label} must be a Buffer, Uint8Array or string`);
}
