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
 * Parameter order the header is serialized in for authentication.
 *
 * Profile parameters come first in this order; any other parameter follows in
 * the order the header carries it.
 */
const HEADER_PARAM_ORDER = ["alg", "enc", "kid", "crit", "exp", "iat"];

/**
 * Build the additional authenticated data for a compact token.
 *
 * @param {object} header the parsed protected header
 * @returns {Buffer}
 */
function aadFor(header) {
  const canonical = {};
  for (const name of HEADER_PARAM_ORDER) {
    if (Object.prototype.hasOwnProperty.call(header, name)) {
      canonical[name] = header[name];
    }
  }
  for (const name of Object.keys(header)) {
    if (!Object.prototype.hasOwnProperty.call(canonical, name)) {
      canonical[name] = header[name];
    }
  }
  return Buffer.from(JSON.stringify(canonical), "ascii");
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
