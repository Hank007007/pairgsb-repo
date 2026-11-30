"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");
const crypto = require("node:crypto");

const { decrypt, TAG_LENGTH, IV_LENGTH } = require("../lib/crypto");

const KEY = Buffer.alloc(32, 0x2a);
const IV = Buffer.alloc(12, 0x0b);

function aadBytes(text) {
  return Buffer.from(text, "ascii");
}

function seal(plaintext, aad, key = KEY, iv = IV) {
  const cipher = crypto.createCipheriv("aes-256-gcm", key, iv, { authTagLength: 16 });
  cipher.setAAD(aad);
  const ciphertext = Buffer.concat([cipher.update(plaintext), cipher.final()]);
  return { ciphertext, tag: cipher.getAuthTag() };
}

const HEADER_TEXT = '{"alg":"dir","enc":"A256GCM","kid":"key1"}';

test("the profile fixes the tag at 16 octets", () => {
  assert.equal(TAG_LENGTH, 16);
});

test("the profile fixes the iv at 12 octets", () => {
  assert.equal(IV_LENGTH, 12);
});

test("decrypt returns the plaintext for a well formed message", () => {
  const plaintext = Buffer.from('{"sub":"alice"}', "utf8");
  const { ciphertext, tag } = seal(plaintext, aadBytes(HEADER_TEXT));
  assert.deepEqual(decrypt(KEY, IV, ciphertext, tag, aadBytes(HEADER_TEXT)), plaintext);
});

test("decrypt accepts an empty ciphertext", () => {
  const plaintext = Buffer.alloc(0);
  const { ciphertext, tag } = seal(plaintext, aadBytes(HEADER_TEXT));
  assert.deepEqual(decrypt(KEY, IV, ciphertext, tag, aadBytes(HEADER_TEXT)), plaintext);
});

test("decrypt rejects a key that is not 256 bits", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  assert.throws(() => decrypt(Buffer.alloc(16), IV, ciphertext, tag, aad), /CRY-001/);
});

test("decrypt rejects an iv of the wrong length", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  assert.throws(() => decrypt(KEY, Buffer.alloc(8), ciphertext, tag, aad), /CRY-001/);
});

test("decrypt rejects a tag of the wrong length", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  assert.throws(() => decrypt(KEY, IV, ciphertext, tag.subarray(0, 12), aad), /CRY-001/);
});

test("decrypt rejects a tampered tag", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  const bad = Buffer.from(tag);
  bad[0] ^= 0xff;
  assert.throws(() => decrypt(KEY, IV, ciphertext, bad, aad), /CRY-002/);
});

test("decrypt rejects a wrong aad", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  assert.throws(() => decrypt(KEY, IV, ciphertext, tag, aadBytes("other")), /CRY-002/);
});

test("decrypt rejects a wrong key", () => {
  const plaintext = Buffer.from("x");
  const aad = aadBytes(HEADER_TEXT);
  const { ciphertext, tag } = seal(plaintext, aad);
  assert.throws(
    () => decrypt(Buffer.alloc(32, 0x7f), IV, ciphertext, tag, aad),
    /CRY-002/
  );
});
