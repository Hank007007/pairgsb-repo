import { EnvelopeFormatError } from '../errors.js';
import { b64u, isNonEmptyString, unb64u } from '../util/bytes.js';

export const ENVELOPE_FORMAT = 'dekfence.envelope/1';

/**
 * The envelope is self-describing: the header names the KEK and version that
 * wrapped the DEK, records the encryption context, and carries the wrapped DEK
 * so the payload can be opened without out-of-band key material.
 */
export function encodeEnvelope(parts) {
  const header = {
    fmt: ENVELOPE_FORMAT,
    kekId: parts.kekId,
    keyVersion: parts.keyVersion,
    context: parts.context,
    wrappedDek: parts.wrappedDek,
    nonce: b64u(parts.nonce),
    ciphertext: b64u(parts.ciphertext),
    tag: b64u(parts.tag)
  };
  return b64u(Buffer.from(JSON.stringify(header), 'utf8'));
}

export function decodeEnvelope(envelope) {
  let raw;
  try {
    const text = typeof envelope === 'string' ? unb64u(envelope).toString('utf8') : null;
    if (text === null) throw new Error('envelope must be a string');
    raw = JSON.parse(text);
  } catch {
    throw new EnvelopeFormatError('envelope is not valid base64url JSON');
  }
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) {
    throw new EnvelopeFormatError('envelope header must be an object');
  }
  if (raw.fmt !== ENVELOPE_FORMAT) {
    throw new EnvelopeFormatError(`unsupported envelope format: ${String(raw.fmt)}`);
  }
  if (!isNonEmptyString(raw.kekId)) throw new EnvelopeFormatError('envelope is missing kekId');
  if (!Number.isInteger(raw.keyVersion)) throw new EnvelopeFormatError('envelope is missing keyVersion');
  if (!isNonEmptyString(raw.wrappedDek)) throw new EnvelopeFormatError('envelope is missing wrappedDek');
  if (!isNonEmptyString(raw.nonce)) throw new EnvelopeFormatError('envelope is missing nonce');
  if (!isNonEmptyString(raw.ciphertext)) throw new EnvelopeFormatError('envelope is missing ciphertext');
  if (!isNonEmptyString(raw.tag)) throw new EnvelopeFormatError('envelope is missing tag');
  let nonce;
  let ciphertext;
  let tag;
  try {
    nonce = unb64u(raw.nonce);
    ciphertext = unb64u(raw.ciphertext);
    tag = unb64u(raw.tag);
  } catch {
    throw new EnvelopeFormatError('envelope has non-base64url fields');
  }
  return {
    fmt: raw.fmt,
    kekId: raw.kekId,
    keyVersion: raw.keyVersion,
    context: raw.context,
    wrappedDek: raw.wrappedDek,
    nonce,
    ciphertext,
    tag
  };
}

export function readHeader(envelope) {
  const decoded = decodeEnvelope(envelope);
  const { wrappedDek, nonce, ciphertext, tag, ...header } = decoded;
  return header;
}

/**
 * Re-encodes a decoded envelope. Useful for tooling that needs to inspect or
 * move an envelope between records.
 */
export function reencodeEnvelope(decoded) {
  return encodeEnvelope(decoded);
}
