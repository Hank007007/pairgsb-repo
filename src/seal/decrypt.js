import { createDecipheriv } from 'node:crypto';
import { IntegrityError } from '../errors.js';
import { buildAad } from './aad.js';
import { decodeEnvelope } from './envelope.js';
import { validateContext } from './context.js';
import { canonicalJson } from '../util/canonical.js';

const ALG = 'aes-256-gcm';
const TAG_BYTES = 16;

/**
 * Opens an envelope and returns the plaintext together with the KEK identity
 * that wrapped its DEK.
 */
export async function open({ provider, context, envelope }) {
  validateContext(context);
  const decoded = decodeEnvelope(envelope);
  assertHeaderContext(decoded.context, context);
  const entry = await provider.forDecrypt(
    context,
    decoded.kekId,
    decoded.keyVersion,
    decoded.wrappedDek
  );
  let plaintext;
  try {
    const decipher = createDecipheriv(ALG, entry.dek, decoded.nonce, { authTagLength: TAG_BYTES });
    decipher.setAAD(buildAad(context));
    decipher.setAuthTag(decoded.tag);
    plaintext = Buffer.concat([decipher.update(decoded.ciphertext), decipher.final()]);
  } catch {
    throw new IntegrityError('ciphertext failed authentication');
  }
  return {
    plaintext,
    kekId: decoded.kekId,
    keyVersion: decoded.keyVersion,
    context: decoded.context
  };
}

/**
 * The header is a lookup hint, not trusted input. Its recorded context must
 * match the validated caller context exactly; any edit surfaces as an
 * authentication failure.
 */
function assertHeaderContext(headerContext, callerContext) {
  if (
    !headerContext ||
    typeof headerContext !== 'object' ||
    Array.isArray(headerContext) ||
    canonicalJson(headerContext) !== canonicalJson(callerContext)
  ) {
    throw new IntegrityError('envelope context does not match the supplied context');
  }
}
