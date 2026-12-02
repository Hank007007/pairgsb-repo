import { canonicalBytes } from '../util/canonical.js';

const AAD_PREFIX = 'dekfence/aad/v1';

/**
 * Builds the additional authenticated data for a payload.
 *
 * The AAD is derived from the encryption context so that a payload only
 * authenticates under the context it was sealed with.
 */
export function buildAad(context) {
  const bound = {
    purpose: context.purpose,
    field: context.field
  };
  return Buffer.concat([Buffer.from(`${AAD_PREFIX}|`, 'utf8'), canonicalBytes(bound)]);
}

export function aadDigest(context) {
  return buildAad(context).toString('base64url');
}
