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
 * Parse one JSON value while tracking object member names.
 *
 * JSON.parse silently keeps the last occurrence of a duplicated key, which
 * section 6.3 forbids at every level of the claims document. This parser is
 * strict about structure and rejects a document that repeats any object
 * member name; arrays and the scalar values inside them are unaffected.
 *
 * @param {string} text
 * @returns {*}
 */
function parseStrictJson(text) {
  let index = 0;

  function skipWhitespace() {
    while (index < text.length && " \t\r\n".includes(text[index])) {
      index += 1;
    }
  }

  function parseString() {
    index += 1;
    let value = "";
    while (index < text.length) {
      const char = text[index];
      if (char === '"') {
        index += 1;
        return value;
      }
      if (char === "\\") {
        const escaped = text[index + 1];
        if (escaped === "u") {
          const codeUnit = parseInt(text.slice(index + 2, index + 6), 16);
          index += 6;
          if (codeUnit >= 0xd800 && codeUnit <= 0xdbff && text[index] === "\\" && text[index + 1] === "u") {
            const lowSurrogate = parseInt(text.slice(index + 2, index + 6), 16);
            if (lowSurrogate < 0xdc00 || lowSurrogate > 0xdfff) {
              throw new Error("high surrogate must be followed by a low surrogate");
            }
            index += 6;
            value += String.fromCodePoint(
              ((codeUnit - 0xd800) << 10) + (lowSurrogate - 0xdc00) + 0x10000
            );
          } else {
            if (codeUnit >= 0xd800 && codeUnit <= 0xdfff) {
              throw new Error("lone surrogate in unicode escape");
            }
            value += String.fromCodePoint(codeUnit);
          }
        } else {
          const simple = { '"': '"', "\\": "\\", "/": "/", b: "\b", f: "\f", n: "\n", r: "\r", t: "\t" };
          if (!(escaped in simple)) throw new Error("invalid escape sequence");
          value += simple[escaped];
          index += 2;
        }
      } else {
        value += char;
        index += 1;
      }
    }
    throw new Error("unterminated string");
  }

  function parseValue() {
    skipWhitespace();
    const char = text[index];
    if (char === "{") return parseObject();
    if (char === "[") return parseArray();
    if (char === '"') return parseString();
    if (char === "t" || char === "f" || char === "n") return parseLiteral();
    return parseNumber();
  }

  function parseObject() {
    index += 1;
    const object = {};
    skipWhitespace();
    if (text[index] === "}") {
      index += 1;
      return object;
    }
    while (true) {
      skipWhitespace();
      if (text[index] !== '"') throw new Error("expected a member name");
      const name = parseString();
      if (Object.prototype.hasOwnProperty.call(object, name)) {
        throw new Error(`duplicate member name ${JSON.stringify(name)}`);
      }
      skipWhitespace();
      if (text[index] !== ":") throw new Error("expected ':' after member name");
      index += 1;
      object[name] = parseValue();
      skipWhitespace();
      if (text[index] === ",") {
        index += 1;
        continue;
      }
      if (text[index] === "}") {
        index += 1;
        return object;
      }
      throw new Error("expected ',' or '}' in object");
    }
  }

  function parseArray() {
    index += 1;
    const array = [];
    skipWhitespace();
    if (text[index] === "]") {
      index += 1;
      return array;
    }
    while (true) {
      array.push(parseValue());
      skipWhitespace();
      if (text[index] === ",") {
        index += 1;
        continue;
      }
      if (text[index] === "]") {
        index += 1;
        return array;
      }
      throw new Error("expected ',' or ']' in array");
    }
  }

  function parseLiteral() {
    for (const literal of ["true", "false", "null"]) {
      if (text.startsWith(literal, index)) {
        index += literal.length;
        return JSON.parse(literal);
      }
    }
    throw new Error("invalid literal");
  }

  function parseNumber() {
    const start = index;
    if (text[index] === "-") index += 1;
    while (index < text.length && /[0-9.eE+-]/.test(text[index])) {
      index += 1;
    }
    const literal = text.slice(start, index);
    if (!/^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$/.test(literal)) {
      throw new Error(`invalid number ${JSON.stringify(literal)}`);
    }
    return Number(literal);
  }

  const value = parseValue();
  skipWhitespace();
  if (index !== text.length) {
    throw new Error("trailing data after JSON document");
  }
  return value;
}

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
    claims = parseStrictJson(plaintext.toString("utf8"));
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

  const { header, raw } = parseProtected(protectedSegment);

  assertProfile(header);
  checkCrit(header);

  const key = resolveKid(header, keyring);

  const iv = decodeSegment(ivSegment);
  const ciphertext = decodeSegment(ciphertextSegment);
  const tag = decodeSegment(tagSegment);
  const aad = aadFor(raw);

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
  checkCrit(header);
  return header;
}

module.exports = {
  open,
  peek,
};
