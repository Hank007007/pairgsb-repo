"use strict";

/**
 * Token minting helpers used by the test suite.
 *
 * These helpers build compact tokens the way a sender does: the protected
 * header text is produced once and used both as the segment and as the AAD, so
 * minted tokens are canonical and self consistent.
 */

const crypto = require("node:crypto");
const { encodeSegment } = require("../lib/compact");

const IV_LENGTH = 12;

function defaultKey(fill = 0x2a) {
  return Buffer.alloc(32, fill);
}

function headerText(header) {
  return JSON.stringify(header);
}

function claimsText(claims) {
  return JSON.stringify(claims);
}

/**
 * Encrypt a claims document under the profile and return a compact token.
 *
 * @param {object} options
 * @param {object} options.header    protected header object
 * @param {object} options.claims    claims document
 * @param {Buffer} options.key       content encryption key
 * @param {Buffer} [options.iv]      12 byte IV
 * @param {string} [options.protectedText] override the serialized header text
 * @param {string} [options.claimsJson]     override the serialized claims text
 * @returns {string} compact token
 */
function mint({
  header,
  claims,
  key,
  iv = Buffer.alloc(IV_LENGTH, 0x0b),
  protectedText,
  claimsJson,
}) {
  const text = protectedText === undefined ? headerText(header) : protectedText;
  const plaintext = Buffer.from(
    claimsJson === undefined ? claimsText(claims) : claimsJson,
    "utf8"
  );

  const cipher = crypto.createCipheriv("aes-256-gcm", key, iv, {
    authTagLength: 16,
  });
  cipher.setAAD(Buffer.from(text, "ascii"));
  const ciphertext = Buffer.concat([cipher.update(plaintext), cipher.final()]);
  const tag = cipher.getAuthTag();

  return [
    encodeSegment(Buffer.from(text, "utf8")),
    "",
    encodeSegment(iv),
    encodeSegment(ciphertext),
    encodeSegment(tag),
  ].join(".");
}

module.exports = {
  IV_LENGTH,
  defaultKey,
  headerText,
  claimsText,
  mint,
};
