"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");

const { encodeSegment } = require("../lib/compact");
const {
  ALG_WHITELIST,
  ENC_WHITELIST,
  CRIT_SUPPORTED,
  parseProtected,
  assertProfile,
  checkCrit,
  resolveKid,
} = require("../lib/headers");

function headerSegment(header) {
  return encodeSegment(Buffer.from(JSON.stringify(header), "utf8"));
}

const PROFILE_HEADER = { alg: "dir", enc: "A256GCM", kid: "key1" };

test("parseProtected returns the header object", () => {
  const { header } = parseProtected(headerSegment(PROFILE_HEADER));
  assert.deepEqual(header, PROFILE_HEADER);
});

test("parseProtected also returns the raw segment bytes", () => {
  const segment = headerSegment(PROFILE_HEADER);
  const { raw } = parseProtected(segment);
  assert.equal(raw.toString("utf8"), JSON.stringify(PROFILE_HEADER));
});

test("parseProtected rejects a header that is not a JSON object", () => {
  const arraySegment = encodeSegment(Buffer.from("[1,2,3]", "utf8"));
  assert.throws(() => parseProtected(arraySegment), /HDR-001/);
});

test("parseProtected rejects a header that is not JSON", () => {
  const junk = encodeSegment(Buffer.from("not json", "utf8"));
  assert.throws(() => parseProtected(junk), /HDR-001/);
});

test("the profile whitelist names dir and A256GCM", () => {
  assert.deepEqual([...ALG_WHITELIST], ["dir"]);
  assert.deepEqual([...ENC_WHITELIST], ["A256GCM"]);
});

test("assertProfile accepts the profile algorithm and mode", () => {
  assert.doesNotThrow(() => assertProfile(PROFILE_HEADER));
});

test("assertProfile rejects an unknown mode", () => {
  assert.throws(() => assertProfile({ alg: "dir", enc: "A128GCM" }), /HDR-002/);
});

test("checkCrit accepts a supported critical parameter that is present", () => {
  const header = { ...PROFILE_HEADER, crit: ["exp"], exp: 2000000000 };
  assert.doesNotThrow(() => checkCrit(header));
});

test("checkCrit accepts several supported critical parameters", () => {
  const header = { ...PROFILE_HEADER, crit: ["exp", "iat"], exp: 2000000000, iat: 1900000000 };
  assert.doesNotThrow(() => checkCrit(header));
});

test("checkCrit rejects a critical parameter that is not supported", () => {
  const header = { ...PROFILE_HEADER, crit: ["zzz"], zzz: 1 };
  assert.throws(() => checkCrit(header), /HDR-003/);
});

test("checkCrit does nothing when crit is absent", () => {
  assert.doesNotThrow(() => checkCrit(PROFILE_HEADER));
});

test("crit support covers exp and iat", () => {
  assert.deepEqual([...CRIT_SUPPORTED].sort(), ["exp", "iat"]);
});

test("resolveKid returns the key registered for the kid", () => {
  const key = Buffer.alloc(32, 0x11);
  const keyring = new Map([["key1", key]]);
  assert.equal(resolveKid({ kid: "key1" }, keyring), key);
});

test("resolveKid rejects a missing kid", () => {
  assert.throws(() => resolveKid({}, new Map([["key1", Buffer.alloc(32)]])), /HDR-004/);
});

test("resolveKid rejects an unknown kid", () => {
  assert.throws(() => resolveKid({ kid: "nope" }, new Map()), /HDR-004/);
});
