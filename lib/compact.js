"use strict";

/**
 * Compact serialization helpers for the segseal partner profile.
 *
 * A compact token carries five segments separated by "." — protected header,
 * encrypted key, IV, ciphertext, authentication tag. This module only owns the
 * transport shape of those segments; interpreting their contents belongs to
 * lib/headers.js and lib/crypto.js.
 */

const SEGMENT_COUNT = 5;
const BASE64URL_RE = /^[A-Za-z0-9_-]*$/;

/**
 * Split a compact serialization into its five raw segments.
 *
 * The segments are returned as the exact strings that appear in the token, in
 * transport order. No trimming, normalization or decoding is performed here.
 *
 * @param {string} token
 * @returns {string[]} five raw segments
 * @throws {Error} INT-001 when the input is not a five part compact token
 */
function split(token) {
  if (typeof token !== "string") {
    throw new Error("INT-001: compact token must be a string");
  }
  const parts = token.split(".");
  if (parts.length !== SEGMENT_COUNT) {
    throw new Error(
      `INT-001: compact token must have ${SEGMENT_COUNT} segments, got ${parts.length}`
    );
  }
  return parts;
}

/**
 * Decode one compact segment into bytes.
 *
 * Profile section 2.1 admits exactly one textual form per byte string: the
 * canonical unpadded base64url spelling. Padding, the standard base64
 * alphabet and non-zero unused trailing bits all describe bytes that already
 * have a canonical spelling, so a segment is accepted only when re-encoding
 * its decoded bytes reproduces the input character for character.
 *
 * @param {string} segment
 * @returns {Buffer}
 * @throws {Error} INT-002 when the segment is not decodable
 */
function decodeSegment(segment) {
  if (typeof segment !== "string") {
    throw new Error("INT-002: segment must be a string");
  }
  if (!BASE64URL_RE.test(segment)) {
    throw new Error("INT-002: segment must use the unpadded base64url alphabet");
  }
  const bytes = Buffer.from(segment, "base64url");
  if (encodeSegment(bytes) !== segment) {
    throw new Error("INT-002: segment is not the canonical base64url encoding of its bytes");
  }
  return bytes;
}

/**
 * Encode bytes as a compact segment.
 *
 * @param {Buffer|Uint8Array} bytes
 * @returns {string}
 */
function encodeSegment(bytes) {
  return Buffer.from(bytes).toString("base64url");
}

/**
 * Decode a segment that is expected to carry UTF-8 JSON or other text.
 *
 * @param {string} segment
 * @returns {string}
 */
function decodeSegmentUtf8(segment) {
  return decodeSegment(segment).toString("utf8");
}

module.exports = {
  SEGMENT_COUNT,
  split,
  decodeSegment,
  encodeSegment,
  decodeSegmentUtf8,
};
