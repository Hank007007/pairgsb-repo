"use strict";

/**
 * Protected header handling for the segseal partner profile.
 *
 * The protected header travels as the first compact segment. It is decoded
 * once, its parameters are validated against the profile, and the key that
 * matches its `kid` is selected from the keyring.
 */

const { decodeSegmentUtf8 } = require("./compact");

const ALG_WHITELIST = new Set(["dir"]);
const ENC_WHITELIST = new Set(["A256GCM"]);
const CRIT_SUPPORTED = new Set(["exp", "iat"]);

/**
 * Decode the protected header segment and parse it as a JSON object.
 *
 * @param {string} segment
 * @returns {{ header: object, raw: Buffer }} parsed header plus the raw bytes
 * @throws {Error} HDR-001 when the segment is not a JSON object
 */
function parseProtected(segment) {
  let text;
  try {
    text = decodeSegmentUtf8(segment);
  } catch (err) {
    throw new Error(`HDR-001: protected header is not decodable: ${err.message}`);
  }

  let header;
  try {
    header = JSON.parse(text);
  } catch (err) {
    throw new Error(`HDR-001: protected header is not JSON: ${err.message}`);
  }

  if (header === null || typeof header !== "object" || Array.isArray(header)) {
    throw new Error("HDR-001: protected header must be a JSON object");
  }

  return { header, raw: Buffer.from(text, "utf8") };
}

/**
 * Apply the profile whitelist to the header parameters.
 *
 * @param {object} header
 * @throws {Error} HDR-002 when alg or enc is outside the profile
 */
function assertProfile(header) {
  if (!ALG_WHITELIST.has(header.alg)) {
    throw new Error(`HDR-002: alg ${JSON.stringify(header.alg)} is not accepted by this profile`);
  }
  if (!ENC_WHITELIST.has(header.enc)) {
    throw new Error(`HDR-002: enc ${JSON.stringify(header.enc)} is not accepted by this profile`);
  }
}

/**
 * Validate the critical parameter list.
 *
 * @param {object} header
 * @throws {Error} HDR-003 when crit names an extension this layer does not know
 */
function checkCrit(header) {
  if (header.crit === undefined) {
    return;
  }
  const supported = [...CRIT_SUPPORTED].join(",");
  for (const name of header.crit) {
    if (!supported.includes(name)) {
      throw new Error(`HDR-003: critical header ${JSON.stringify(name)} is not supported`);
    }
  }
}

/**
 * Select the decryption key for the header.
 *
 * @param {object} header
 * @param {Map<string, Buffer>} keyring
 * @returns {Buffer}
 * @throws {Error} HDR-004 when the kid is missing or unknown
 */
function resolveKid(header, keyring) {
  const kid = header.kid;
  if (typeof kid !== "string" || kid.length === 0) {
    throw new Error("HDR-004: protected header must carry a kid");
  }
  const bare = kid.slice(kid.lastIndexOf(":") + 1);
  const key = keyring.get(bare);
  if (!key) {
    throw new Error(`HDR-004: no key for kid ${JSON.stringify(kid)}`);
  }
  return key;
}

module.exports = {
  ALG_WHITELIST,
  ENC_WHITELIST,
  CRIT_SUPPORTED,
  parseProtected,
  assertProfile,
  checkCrit,
  resolveKid,
};
