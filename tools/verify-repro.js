"use strict";

/**
 * Adversarial verification for the partner-reported issues.
 *
 * Each check mints or assembles a token by hand and asserts the profile
 * verdict from docs/jwe-profile.md. This file is not part of node --test.
 */

const crypto = require("node:crypto");
const { open, peek } = require("../lib/intake");
const { mint } = require("./token-fixtures");
const { encodeSegment, split } = require("../lib/compact");

const keyA = Buffer.alloc(32, 0x2a);
const keyB = Buffer.alloc(32, 0x7f);
const HEADER = { alg: "dir", enc: "A256GCM", kid: "key1" };
const B64URL = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";

let failures = 0;

function check(name, fn, expected) {
  let outcome;
  try {
    fn();
    outcome = "accepted";
  } catch (err) {
    outcome = err.message.split(":")[0];
  }
  const ok = outcome === expected;
  if (!ok) failures += 1;
  console.log(`${ok ? "OK  " : "FAIL"} ${name}: got ${outcome}, want ${expected}`);
}

function standardBase64(segment) {
  return segment.replace(/-/g, "+").replace(/_/g, "/");
}

function ivWithUrlChars() {
  for (;;) {
    const iv = crypto.randomBytes(12);
    const segment = encodeSegment(iv);
    if (segment.includes("-") || segment.includes("_")) return { iv, segment };
  }
}

function tagWithDirtyTrailingBits(canonicalTag) {
  const lastIndex = B64URL.indexOf(canonicalTag[canonicalTag.length - 1]);
  const dirtyIndex = (lastIndex & ~3) | 1;
  return canonicalTag.slice(0, -1) + B64URL[dirtyIndex];
}

const ring = new Map([["key1", keyA]]);
const namespacedRing = new Map([
  ["a:key1", keyA],
  ["b:key1", keyB],
  ["key1", keyA],
]);

// 1. Encoding: "=" padding on the tag segment.
{
  const segments = split(mint({ header: HEADER, claims: { sub: "alice" }, key: keyA }));
  segments[4] = Buffer.from(segments[4], "base64url").toString("base64");
  check("tag segment with = padding is INT-002", () => open(segments.join("."), ring), "INT-002");
}

// 2. Encoding: standard base64 alphabet in the iv segment.
{
  const token = mint({
    header: HEADER,
    claims: { sub: "alice" },
    key: keyA,
    iv: ivWithUrlChars().iv,
  });
  const segments = split(token);
  const standard = standardBase64(segments[2]);
  if (standard === segments[2]) throw new Error("test iv did not contain url-safe chars");
  segments[2] = standard;
  check("iv segment using + and / is INT-002", () => open(segments.join("."), ring), "INT-002");
}

// 3. Encoding: non-zero unused trailing bits on the tag segment.
{
  const token = mint({ header: HEADER, claims: { sub: "alice" }, key: keyA });
  const segments = split(token);
  const dirty = tagWithDirtyTrailingBits(segments[4]);
  if (!Buffer.from(dirty, "base64url").equals(Buffer.from(segments[4], "base64url"))) {
    throw new Error("dirty tag did not decode to the same bytes");
  }
  segments[4] = dirty;
  check("tag segment with non-zero trailing bits is INT-002", () => open(segments.join("."), ring), "INT-002");
}

// 4. Header: reordered keys, authenticated under the bytes actually sent.
{
  const token = mint({
    header: HEADER,
    claims: { sub: "alice" },
    key: keyA,
    protectedText: '{"kid":"key1","enc":"A256GCM","alg":"dir"}',
  });
  check("reordered header keys open successfully", () => open(token, ring), "accepted");
}

// 5. Header: insignificant whitespace.
{
  const token = mint({
    header: HEADER,
    claims: { sub: "alice" },
    key: keyA,
    protectedText: '{ "alg" : "dir" , "enc" : "A256GCM" , "kid" : "key1" }',
  });
  check("whitespace in header opens successfully", () => open(token, ring), "accepted");
}

// 6. crit: a bare string is not a critical list.
{
  const header = { alg: "dir", enc: "A256GCM", kid: "key1", crit: "exp", exp: 2000000000 };
  const token = mint({ header, claims: { sub: "alice" }, key: keyA });
  check("crit as a string is HDR-003 on open", () => open(token, ring), "HDR-003");
  check("crit as a string is HDR-003 on peek", () => peek(token), "HDR-003");
}

// 7. crit: named parameter absent from the header.
{
  const header = { alg: "dir", enc: "A256GCM", kid: "key1", crit: ["exp"] };
  const token = mint({ header, claims: { sub: "alice" }, key: keyA });
  check("crit naming an absent parameter is HDR-003", () => open(token, ring), "HDR-003");
}

// 7b. crit: unsupported name and duplicate entries.
{
  const unsupported = mint({
    header: { alg: "dir", enc: "A256GCM", kid: "key1", crit: ["zzz"], zzz: 1 },
    claims: { sub: "alice" },
    key: keyA,
  });
  check("crit naming an unsupported parameter is HDR-003", () => open(unsupported, ring), "HDR-003");

  const duplicate = mint({
    header: { alg: "dir", enc: "A256GCM", kid: "key1", crit: ["exp", "exp"], exp: 1 },
    claims: { sub: "alice" },
    key: keyA,
  });
  check("duplicate crit entries are HDR-003", () => open(duplicate, ring), "HDR-003");
}

// 8. kid namespaces: a:key1 must not resolve through the b:key1 entry.
{
  const tokenA = mint({
    header: { alg: "dir", enc: "A256GCM", kid: "a:key1" },
    claims: { sub: "alice" },
    key: keyA,
  });
  const tokenB = mint({
    header: { alg: "dir", enc: "A256GCM", kid: "b:key1" },
    claims: { sub: "mallory" },
    key: keyB,
  });
  check("a:key1 token opens under the a:key1 key", () => open(tokenA, namespacedRing), "accepted");
  check("b:key1 token opens under the b:key1 key", () => open(tokenB, namespacedRing), "accepted");

  const claimsA = (() => {
    try { return open(tokenA, namespacedRing); } catch { return { sub: "<rejected>" }; }
  })();
  const claimsB = (() => {
    try { return open(tokenB, namespacedRing); } catch { return { sub: "<rejected>" }; }
  })();
  console.log(`     a:key1 claims=${JSON.stringify(claimsA)} b:key1 claims=${JSON.stringify(claimsB)}`);
  if (claimsA.sub !== "alice" || claimsB.sub !== "mallory") failures += 1;

  const onlyB = new Map([["b:key1", keyB]]);
  check("a:key1 token is HDR-004 when only b:key1 exists", () => open(tokenA, onlyB), "HDR-004");
}

// 9. RSA1_5 must be rejected consistently by both entry points.
{
  const token = mint({
    header: { alg: "RSA1_5", enc: "A256GCM", kid: "key1" },
    claims: { sub: "alice" },
    key: keyA,
  });
  check("RSA1_5 is HDR-002 on open", () => open(token, ring), "HDR-002");
  check("RSA1_5 is HDR-002 on peek", () => peek(token), "HDR-002");
}

// 10. Duplicate claim names at top level and in nested objects.
{
  const token = mint({
    header: HEADER,
    key: keyA,
    claims: undefined,
    claimsJson: '{"sub":"alice","sub":"mallory"}',
  });
  check("duplicate top level claim names are INT-003", () => open(token, ring), "INT-003");

  const nested = mint({
    header: HEADER,
    key: keyA,
    claims: undefined,
    claimsJson: '{"sub":"alice","meta":{"role":"x","role":"y"}}',
  });
  check("duplicate nested claim names are INT-003", () => open(nested, ring), "INT-003");

  const arraysOk = mint({
    header: HEADER,
    key: keyA,
    claims: undefined,
    claimsJson: '{"sub":"alice","groups":[{"k":"v"},{"k":"v"}]}',
  });
  check("repeated values inside arrays are accepted", () => open(arraysOk, ring), "accepted");
}

// 11. Happy path still works after all the hardening.
{
  const token = mint({ header: HEADER, claims: { sub: "alice", iss: "segseal" }, key: keyA });
  check("canonical happy path token opens", () => open(token, ring), "accepted");
  check("canonical happy path token peeks", () => peek(token), "accepted");
}

console.log(failures === 0 ? "\nall repro checks pass" : `\n${failures} repro check(s) failed`);
process.exit(failures === 0 ? 0 : 1);
