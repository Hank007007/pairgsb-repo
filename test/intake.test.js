"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");

const { open, peek } = require("../lib/intake");
const { encodeSegment, split } = require("../lib/compact");
const { defaultKey, mint } = require("../tools/token-fixtures");

const KEY = defaultKey();
const KEYRING = new Map([["key1", KEY]]);

const HEADER = { alg: "dir", enc: "A256GCM", kid: "key1" };

function tokenFor(claims = { sub: "alice", iss: "segseal" }, header = HEADER) {
  return mint({ header, claims, key: KEY });
}

test("open returns the claims of a well formed token", () => {
  const claims = { sub: "alice", iss: "segseal", n: 7 };
  assert.deepEqual(open(tokenFor(claims), KEYRING), claims);
});

test("open handles a header that carries extra parameters", () => {
  const header = { alg: "dir", enc: "A256GCM", kid: "key1", typ: "JWT" };
  const claims = { sub: "bob" };
  assert.deepEqual(open(tokenFor(claims, header), KEYRING), claims);
});

test("open handles a header with crit naming exp", () => {
  const header = { alg: "dir", enc: "A256GCM", kid: "key1", crit: ["exp"], exp: 2000000000 };
  const claims = { sub: "carol" };
  assert.deepEqual(open(tokenFor(claims, header), KEYRING), claims);
});

test("open returns claims from a token with an empty claims document", () => {
  assert.deepEqual(open(tokenFor({}), KEYRING), {});
});

test("open rejects a token that does not have five segments", () => {
  assert.throws(() => open("a.b.c.d", KEYRING), /INT-001/);
});

test("open rejects a non empty encrypted key segment", () => {
  const segments = split(tokenFor());
  segments[1] = encodeSegment(Buffer.from([1]));
  assert.throws(() => open(segments.join("."), KEYRING), /INT-004/);
});

test("open rejects a token whose key is not in the keyring", () => {
  const header = { alg: "dir", enc: "A256GCM", kid: "unknown" };
  assert.throws(() => open(tokenFor({}, header), KEYRING), /HDR-004/);
});

test("open rejects a token whose tag does not verify", () => {
  const segments = split(tokenFor());
  const tag = Buffer.from(segments[4], "base64url");
  tag[0] ^= 0x01;
  segments[4] = encodeSegment(tag);
  assert.throws(() => open(segments.join("."), KEYRING), /CRY-002/);
});

test("open rejects a token whose ciphertext was altered", () => {
  const segments = split(tokenFor());
  const ct = Buffer.from(segments[3], "base64url");
  ct[0] ^= 0x01;
  segments[3] = encodeSegment(ct);
  assert.throws(() => open(segments.join("."), KEYRING), /CRY-002/);
});

test("open rejects a token whose mode is not A256GCM", () => {
  const header = { alg: "dir", enc: "A128GCM", kid: "key1" };
  const token = mint({ header, claims: { sub: "x" }, key: KEY });
  assert.throws(() => open(token, KEYRING), /HDR-002/);
});

test("open rejects a token whose enc is missing", () => {
  const header = { alg: "dir", kid: "key1" };
  const token = mint({ header, claims: { sub: "x" }, key: KEY });
  assert.throws(() => open(token, KEYRING), /HDR-002/);
});

test("open rejects a payload that is not a claims object", () => {
  const token = mint({
    header: HEADER,
    key: KEY,
    claims: undefined,
    claimsJson: "[1,2,3]",
  });
  assert.throws(() => open(token, KEYRING), /INT-003/);
});

test("peek returns the parsed protected header", () => {
  const header = { alg: "dir", enc: "A256GCM", kid: "key1", typ: "JWT" };
  assert.deepEqual(peek(tokenFor({ sub: "alice" }, header)), header);
});

test("peek rejects an out of profile mode", () => {
  const header = { alg: "dir", enc: "A128GCM", kid: "key1" };
  assert.throws(() => peek(mint({ header, claims: {}, key: KEY })), /HDR-002/);
});

test("peek does not need a keyring", () => {
  const token = tokenFor({ sub: "alice" });
  assert.equal(peek(token).kid, "key1");
});
