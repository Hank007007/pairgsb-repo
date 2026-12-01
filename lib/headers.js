"use strict";

/**
 * Protected header handling for the segseal partner profile.
 *
 * The protected header travels as the first compact segment. It is decoded
 * once, its parameters are validated against the profile, and the key that
 * matches its `kid` is selected from the keyring.
 */

const { decodeSegment } = require("./compact");

const ALG_WHITELIST = new Set(["dir"]);
const ENC_WHITELIST = new Set(["A256GCM"]);
const CRIT_SUPPORTED = new Set(["exp", "iat"]);

/**
 * Decode the protected header segment and parse it as a JSON object.
 *
 * The returned `raw` buffer holds the segment's own bytes, exactly as they
 * travelled in the token: section 4.2 authenticates those bytes as the AAD,
 * so the header must never be re-serialized for the tag check.
 *
 * @param {string} segment
 * @returns {{ header: object, raw: Buffer }} parsed header plus the raw bytes
 * @throws {Error} HDR-001 when the segment is not a JSON object
 */
function parseProtected(segment) {
  const raw = decodeSegment(segment);
  const text = raw.toString("utf8");

  let header;
  try {
    header = JSON.parse(text);
  } catch (err) {
    throw new Error(`HDR-001: protected header is not JSON: ${err.message}`);
  }

  if (header === null || typeof header !== "object" || Array.isArray(header)) {
    throw new Error("HDR-001: protected header must be a JSON object");
  }

  return { header, raw };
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
 * Section 3.4 imposes three independent obligations: crit is a non-empty
 * array of unique strings, every entry names an extension this layer
 * implements, and every named extension actually appears in the header.
 *
 * @param {object} header
 * @throws {Error} HDR-003 when any part of the crit rule is violated
 */
function checkCrit(header) {
  if (header.crit === undefined) {
    return;
  }
  const crit = header.crit;
  if (!Array.isArray(crit) || crit.length === 0) {
    throw new Error("HDR-003: crit must be a non-empty array of header parameter names");
  }
  const seen = new Set();
  for (const name of crit) {
    if (typeof name !== "string") {
      throw new Error("HDR-003: every crit entry must be a header parameter name");
    }
    if (seen.has(name)) {
      throw new Error(`HDR-003: crit lists ${JSON.stringify(name)} more than once`);
    }
    seen.add(name);
    if (!CRIT_SUPPORTED.has(name)) {
      throw new Error(`HDR-003: critical header ${JSON.stringify(name)} is not supported`);
    }
    if (!Object.prototype.hasOwnProperty.call(header, name)) {
      throw new Error(`HDR-003: critical header ${JSON.stringify(name)} is absent from the protected header`);
    }
  }
}

/**
 * Select the decryption key for the header.
 *
 * The keyring is keyed by the complete kid string (section 4.1): the
 * namespace and the local id together identify one key, so the lookup uses
 * the kid exactly as the token carries it.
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
  const key = keyring.get(kid);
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
