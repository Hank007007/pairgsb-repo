import test from 'node:test';
import assert from 'node:assert/strict';

import {
  decodeEnvelope,
  encodeEnvelope,
  readHeader,
  ENVELOPE_FORMAT
} from '../src/seal/envelope.js';
import { EnvelopeFormatError } from '../src/errors.js';

const parts = {
  kekId: 'kek-main',
  keyVersion: 1,
  context: { tenant: 'acme', purpose: 'billing', field: 'card_last4' },
  wrappedDek: 'd3JhcHBlZA',
  nonce: Buffer.alloc(12, 7),
  ciphertext: Buffer.from('body'),
  tag: Buffer.alloc(16, 3)
};

test('encode/decode round-trips the envelope', () => {
  const decoded = decodeEnvelope(encodeEnvelope(parts));
  assert.equal(decoded.fmt, ENVELOPE_FORMAT);
  assert.equal(decoded.kekId, 'kek-main');
  assert.equal(decoded.keyVersion, 1);
  assert.deepEqual(decoded.nonce, parts.nonce);
  assert.deepEqual(decoded.ciphertext, parts.ciphertext);
  assert.deepEqual(decoded.tag, parts.tag);
});

test('readHeader omits the payload-bearing fields', () => {
  const header = readHeader(encodeEnvelope(parts));
  assert.equal(header.wrappedDek, undefined);
  assert.equal(header.ciphertext, undefined);
  assert.equal(header.kekId, 'kek-main');
});

test('rejects an envelope that is not base64url JSON', () => {
  assert.throws(() => decodeEnvelope('%%%'), EnvelopeFormatError);
});

test('rejects an envelope with an unknown format marker', () => {
  const forged = Buffer.from(
    JSON.stringify({ ...parts, fmt: 'something/else', nonce: 'AAAA' }),
    'utf8'
  ).toString('base64url');
  assert.throws(() => decodeEnvelope(forged), EnvelopeFormatError);
});

test('rejects an envelope with a missing field', () => {
  const forged = Buffer.from(
    JSON.stringify({ fmt: ENVELOPE_FORMAT, kekId: 'kek-main' }),
    'utf8'
  ).toString('base64url');
  assert.throws(() => decodeEnvelope(forged), EnvelopeFormatError);
});
