import { InvalidContextError } from '../errors.js';

export const CONTEXT_FIELDS = ['tenant', 'purpose', 'field'];

/**
 * Returns a normalized copy of an encryption context.
 *
 * The context is a flat object of string fields. Unknown fields are preserved
 * so that callers can attach their own metadata without it being discarded.
 */
export function normalizeContext(context) {
  if (context === null || typeof context !== 'object' || Array.isArray(context)) {
    throw new InvalidContextError('encryption context must be an object');
  }
  const out = {};
  for (const key of Object.keys(context)) {
    out[key] = context[key];
  }
  return out;
}

/**
 * Checks that every required field is present and carries a non-empty string.
 */
export function validateContext(context) {
  if (context === null || typeof context !== 'object' || Array.isArray(context)) {
    throw new InvalidContextError('encryption context must be an object');
  }
  for (const field of CONTEXT_FIELDS) {
    const value = context[field];
    if (value === undefined || value === null) {
      throw new InvalidContextError(`encryption context is missing ${field}`);
    }
    if (typeof value !== 'string' || value.trim().length === 0) {
      throw new InvalidContextError(`encryption context field ${field} must be a non-empty string`);
    }
  }
  return true;
}

export function contextTenant(context) {
  return context && typeof context.tenant === 'string' ? context.tenant : null;
}
