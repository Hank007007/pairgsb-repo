"use strict";

/**
 * Intake entry points for the segseal partner profile.
 *
 * `open()` is the production path: it accepts a compact token, validates the
 * protected header, selects the content encryption key and returns the claims
 * carried in the ciphertext. `peek()` is a debugging helper that exposes the
 * parsed header without touching the ciphertext.
 */

const { split, decodeSegment } = require("./compact");
const {
  parseProtected,
  assertProfile,
  checkCrit,
  resolveKid,
} = require("./headers");
const { aadFor, decrypt } = require("./crypto");

/**
 * Parse the claims document that was carried as the plaintext.
 *
 * @param {Buffer} plaintext
 * @returns {object}
 * @throws {Error} INT-003 when the plaintext is not a JSON object
 */
function parseClaims(plaintext) {
  let claims;
  try {
    claims = JSON.parse(plaintext.toString("utf8"));
  } catch (err) {
    throw new Error(`INT-003: claims are not JSON: ${err.message}`);
  }
  if (claims === null || typeof claims !== "object" || Array.isArray(claims)) {
    throw new Error("INT-003: claims must be a JSON object");
  }
  return claims;
}

/**
 * Open a compact token and return its claims.
 *
 * @param {string} token compact serialization
 * @param {Map<string, Buffer>} keyring kid to content encryption key
 * @returns {object} claims
 */
function open(token, keyring) {
  const [protectedSegment, encryptedKey, ivSegment, ciphertextSegment, tagSegment] =
    split(token);

  if (encryptedKey.length !== 0) {
    throw new Error("INT-004: this profile only supports direct encryption");
  }

  const { header } = parseProtected(protectedSegment);

  if (header.enc !== "A256GCM") {
    throw new Error(`HDR-002: enc ${JSON.stringify(header.enc)} is not accepted by this profile`);
  }
  checkCrit(header);

  const key = resolveKid(header, keyring);

  const iv = decodeSegment(ivSegment);
  const ciphertext = decodeSegment(ciphertextSegment);
  const tag = decodeSegment(tagSegment);
  const aad = aadFor(header);

  const plaintext = decrypt(key, iv, ciphertext, tag, aad);
  return parseClaims(plaintext);
}

/**
 * Inspect the protected header of a compact token without decrypting it.
 *
 * @param {string} token compact serialization
 * @returns {object} the parsed protected header
 */
function peek(token) {
  const [protectedSegment] = split(token);
  const { header } = parseProtected(protectedSegment);
  assertProfile(header);
  return header;
}

module.exports = {
  open,
  peek,
};
