"use strict";

/**
 * Content decryption for the segseal partner profile.
 *
 * The profile uses `dir` with `A256GCM`: the content encryption key is the
 * keyring entry itself, the IV and tag travel in their own compact segments,
 * and the additional authenticated data covers the protected header.
 */

const crypto = require("node:crypto");

const TAG_LENGTH = 16;
const IV_LENGTH = 12;

/**
 * Build the additional authenticated data for a compact token.
 *
 * Section 4.2: the AAD is the protected header segment's own bytes, before
 * any JSON parsing. The header is never re-serialized, so key order and
 * whitespace in the partner's token do not invalidate the tag check.
 *
 * @param {Buffer} raw bytes of the protected header segment
 * @returns {Buffer}
 */
function aadFor(raw) {
  return Buffer.from(raw);
}

/**
 * Decrypt the content ciphertext and verify the authentication tag.
 *
 * @param {Buffer} key content encryption key
 * @param {Buffer} iv
 * @param {Buffer} ciphertext
 * @param {Buffer} tag
 * @param {Buffer} aad
 * @returns {Buffer} plaintext
 * @throws {Error} CRY-001 on malformed inputs
 * @throws {Error} CRY-002 when the tag does not verify
 */
function decrypt(key, iv, ciphertext, tag, aad) {
  if (key.length !== 32) {
    throw new Error("CRY-001: content encryption key must be 256 bits");
  }
  if (iv.length !== IV_LENGTH) {
    throw new Error(`CRY-001: iv must be ${IV_LENGTH} bytes, got ${iv.length}`);
  }
  if (tag.length !== TAG_LENGTH) {
    throw new Error(`CRY-001: authentication tag must be ${TAG_LENGTH} bytes, got ${tag.length}`);
  }

  const decipher = crypto.createDecipheriv("aes-256-gcm", key, iv, {
    authTagLength: TAG_LENGTH,
  });
  decipher.setAAD(aad);
  decipher.setAuthTag(tag);

  try {
    return Buffer.concat([decipher.update(ciphertext), decipher.final()]);
  } catch (err) {
    throw new Error(`CRY-002: content authentication failed: ${err.message}`);
  }
}

module.exports = {
  TAG_LENGTH,
  IV_LENGTH,
  aadFor,
  decrypt,
};
