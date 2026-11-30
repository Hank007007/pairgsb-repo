"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");

const {
  SEGMENT_COUNT,
  split,
  decodeSegment,
  encodeSegment,
  decodeSegmentUtf8,
} = require("../lib/compact");

test("the compact form has five segments", () => {
  assert.equal(SEGMENT_COUNT, 5);
});

test("split returns the five raw segments untouched", () => {
  const segments = split("head..iv.ct.tag");
  assert.deepEqual(segments, ["head", "", "iv", "ct", "tag"]);
});

test("split keeps segment text exactly as it appears", () => {
  const token = "AAAA..BBBB.CCCC.DDDD";
  const [head, encKey, iv, ct, tag] = split(token);
  assert.equal(head, "AAAA");
  assert.equal(encKey, "");
  assert.equal(iv, "BBBB");
  assert.equal(ct, "CCCC");
  assert.equal(tag, "DDDD");
});

test("split rejects a token without five segments", () => {
  assert.throws(() => split("a.b.c.d"), /INT-001/);
  assert.throws(() => split("a.b.c.d.e.f"), /INT-001/);
});

test("split rejects a non string token", () => {
  assert.throws(() => split(Buffer.from("a.b.c.d.e")), /INT-001/);
});

test("decodeSegment recovers the bytes of a canonical segment", () => {
  const bytes = Buffer.from("segseal", "utf8");
  const segment = encodeSegment(bytes);
  assert.deepEqual(decodeSegment(segment), bytes);
});

test("a canonical segment re-encodes to the same text", () => {
  const samples = [
    Buffer.from('{"alg":"dir"}', "utf8"),
    Buffer.from([0x00]),
    Buffer.from([0xff, 0xee, 0xdd]),
    Buffer.from("claims", "utf8"),
    Buffer.alloc(32, 0x5a),
  ];
  for (const bytes of samples) {
    const segment = encodeSegment(bytes);
    assert.equal(encodeSegment(decodeSegment(segment)), segment);
  }
});

test("decodeSegment handles the empty segment", () => {
  assert.equal(decodeSegment("").length, 0);
});

test("decodeSegmentUtf8 returns text", () => {
  const segment = encodeSegment(Buffer.from("hello", "utf8"));
  assert.equal(decodeSegmentUtf8(segment), "hello");
});
