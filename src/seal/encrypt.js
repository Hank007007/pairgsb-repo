import { createCipheriv } from 'node:crypto';
import { buildAad } from './aad.js';
import { encodeEnvelope } from './envelope.js';
import { uniqueNonce } from './nonce.js';
import { validatePayload, assertPlaintext } from './plaintext.js';
import { validateContext } from './context.js';

const ALG = 'aes-256-gcm';
const TAG_BYTES = 16;

/**
 * Seals one field under the DEK resolved for the caller's context.
 */
export async function seal({ provider, kekId, context, plaintext }) {
  assertPlaintext(plaintext);
  const payload = validatePayload(plaintext);
  validateContext(context);
  const entry = await provider.forEncrypt(context, kekId);
  const nonce = uniqueNonce(entry.usedNonces);
  const cipher = createCipheriv(ALG, entry.dek, nonce, { authTagLength: TAG_BYTES });
  cipher.setAAD(buildAad(context));
  const ciphertext = Buffer.concat([cipher.update(payload), cipher.final()]);
  const tag = cipher.getAuthTag();
  return encodeEnvelope({
    kekId,
    keyVersion: entry.keyVersion,
    context,
    wrappedDek: entry.wrappedDek,
    nonce,
    ciphertext,
    tag
  });
}
