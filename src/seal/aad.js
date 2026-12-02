import { canonicalBytes } from '../util/canonical.js';

const AAD_PREFIX = 'dekfence/aad/v1';

/**
 * Builds the additional authenticated data for a payload.
 *
 * The AAD is derived from the full encryption context (tenant, purpose and
 * field, plus any caller metadata) so that a payload only authenticates under
 * the exact context it was sealed with. Canonical serialization makes the
 * bound bytes independent of key order or insignificant formatting.
 */
export function buildAad(context) {
  return Buffer.concat([
    Buffer.from(`${AAD_PREFIX}|`, 'utf8'),
    canonicalBytes(context)
  ]);
}

export function aadDigest(context) {
  return buildAad(context).toString('base64url');
}
