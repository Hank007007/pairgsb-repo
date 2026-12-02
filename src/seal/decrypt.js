import { createDecipheriv } from 'node:crypto';
import { IntegrityError } from '../errors.js';
import { buildAad } from './aad.js';
import { decodeEnvelope } from './envelope.js';

const ALG = 'aes-256-gcm';
const TAG_BYTES = 16;

/**
 * Opens an envelope and returns the plaintext together with the KEK identity
 * that wrapped its DEK.
 */
export async function open({ provider, context, envelope }) {
  const decoded = decodeEnvelope(envelope);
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
