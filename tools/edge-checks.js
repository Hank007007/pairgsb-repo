"use strict";
const { decodeSegment, encodeSegment } = require("../lib/compact");
const { parseProtected, checkCrit, resolveKid } = require("../lib/headers");
const { open, peek } = require("../lib/intake");
const { mint } = require("./token-fixtures");

const key = Buffer.alloc(32, 0x2a);
const ring = new Map([["key1", key]]);
const H = { alg: "dir", enc: "A256GCM", kid: "key1" };
let pass = 0, fail = 0;
function expectThrow(label, fn, code) {
  try { fn(); console.log(`FAIL ${label}: accepted, want ${code}`); fail++; }
  catch (err) {
    if (err.message.startsWith(code)) { pass++; }
    else { console.log(`FAIL ${label}: got ${err.message.split(":")[0]}, want ${code}`); fail++; }
  }
}
function expectOk(label, fn) {
  try { fn(); pass++; }
  catch (err) { console.log(`FAIL ${label}: threw ${err.message}`); fail++; }
}

// canonical edge samples round-trip
for (const bytes of [Buffer.alloc(0), Buffer.from([0]), Buffer.from([0xff, 0xee, 0xdd]), Buffer.alloc(32, 0x5a)]) {
  expectOk(`roundtrip ${bytes.length} bytes`, () => {
    const s = encodeSegment(bytes);
    if (!decodeSegment(s).equals(bytes)) throw new Error("bytes mismatch");
  });
}
// the only empty segment is the encrypted key; empty iv/tag still decode to empty bytes (length checks happen in decrypt)
expectOk("empty segment decodes to empty", () => { if (decodeSegment("").length !== 0) throw new Error(); });

// alphabet / padding / length / trailing-bit abuses
expectThrow("padding char =", () => decodeSegment(encodeSegment(Buffer.from("segseal")) + "=="), "INT-002");
expectThrow("plus char", () => decodeSegment("YWJjZA+"), "INT-002");
expectThrow("slash char", () => decodeSegment("YWJjZA/"), "INT-002");
expectThrow("whitespace in segment", () => decodeSegment("AAA "), "INT-002");
expectThrow("dirty trailing bits", () => decodeSegment(dirty("YW")), "INT-002");
expectOk("clean trailing bits decode", () => { if (decodeSegment("YQ")[0] !== 0x61) throw new Error(); });
function dirty(s) {
  const alpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";
  const i = alpha.indexOf(s[s.length - 1]);
  return s.slice(0, -1) + alpha[(i & ~3) | 1];
}

// header order/whitespace/escapes all authenticate under their own bytes
for (const text of [
  '{"kid":"key1","enc":"A256GCM","alg":"dir"}',
  '{ "alg" : "dir" , "enc" : "A256GCM" , "kid" : "key1" }',
  '{"alg":"dir","enc":"A256GCM","kid":"key1","note":"a' + String.fromCharCode(92) + '"b"}',
  '{"alg":"dir","enc":"A256GCM","kid":"key1","note":"' + String.fromCharCode(92) + 'u00e9"}',
]) {
  const token = mint({ header: H, claims: { ok: true }, key, protectedText: text });
  expectOk(`header spelling ${text.slice(0, 22)}...`, () => open(token, ring));
}

// protected segment with non-canonical encoding is INT-002 before HDR parsing
{
  const token = mint({ header: H, claims: {}, key });
  const segs = token.split(".");
  segs[0] = segs[0] + "=";
  expectThrow("padded protected segment", () => open(segs.join("."), ring), "INT-002");
}

// crit variants
expectThrow("crit empty array", () => checkCrit({ ...H, crit: [] }), "HDR-003");
expectThrow("crit number", () => checkCrit({ ...H, crit: 3 }), "HDR-003");
expectThrow("crit object", () => checkCrit({ ...H, crit: {} }), "HDR-003");
expectThrow("crit non-string entry", () => checkCrit({ ...H, crit: [1] }), "HDR-003");
expectThrow("crit iat absent", () => checkCrit({ ...H, crit: ["iat"] }), "HDR-003");
expectOk("crit exp+iat present", () => checkCrit({ ...H, crit: ["exp", "iat"], exp: 1, iat: 2 }));

// missing alg now rejected on open too
{
  const token = mint({ header: { enc: "A256GCM", kid: "key1" }, claims: {}, key });
  expectThrow("missing alg on open", () => open(token, ring), "HDR-002");
  expectThrow("missing alg on peek", () => peek(token), "HDR-002");
}
// non-object header
expectThrow("array header", () => parseProtected(encodeSegment(Buffer.from("[1]"))), "HDR-001");
expectThrow("scalar header", () => parseProtected(encodeSegment(Buffer.from("1"))), "HDR-001");
expectThrow("null header", () => parseProtected(encodeSegment(Buffer.from("null"))), "HDR-001");

// kid edge rules
expectThrow("empty kid", () => resolveKid({ kid: "" }, ring), "HDR-004");
expectThrow("numeric kid", () => resolveKid({ kid: 7 }, ring), "HDR-004");
expectOk("namespaced exact match", () => {
  const r = new Map([["segseal:key1", key]]);
  const t = mint({ header: { alg: "dir", enc: "A256GCM", kid: "segseal:key1" }, claims: {}, key });
  open(t, r);
});
expectThrow("namespaced kid no default fallback", () => {
  const r = new Map([["key1", key]]);
  const t = mint({ header: { alg: "dir", enc: "A256GCM", kid: "segseal:key1" }, claims: {}, key });
  open(t, r);
}, "HDR-004");

// duplicate claim variants incl escaped unicode and arrays
for (const json of [
  '{"a":1,"a":2}',
  '{"a":{"b":1,"b":2}}',
  '{"o":{"x":1},"o":{"x":2}}',
  '{"\u0061":1,"a":2}',
  '{"a":1,"b":{"c":1,"c":2}}',
]) {
  const token = mint({ header: H, key, claims: undefined, claimsJson: json });
  expectThrow(`dup claims ${json}`, () => open(token, ring), "INT-003");
}
// well-formed strict JSON shapes still parse
for (const json of [
  '{}',
  '{"n":null,"t":true,"f":false,"i":-1.5e2,"s":"x' + String.fromCharCode(92) + 'u0041","a":[1,2,{}]}',
  '{"groups":[{"k":"v"},{"k":"v"}],"nested":{"arr":[1,1,{"z":1}]}}',
  '{"emoji":"' + String.fromCharCode(92) + 'uD83D' + String.fromCharCode(92) + 'uDE00"}',
]) {
  const token = mint({ header: H, key, claims: undefined, claimsJson: json });
  expectOk(`valid claims ${json.slice(0, 20)}`, () => open(token, ring));
}
// non-object / malformed plaintext stays INT-003
for (const json of ["[1,2,3]", '"scalar"', "42", "null", "true", "{,}", '{"a":}', "strawberry"]) {
  const token = mint({ header: H, key, claims: undefined, claimsJson: json });
  expectThrow(`bad claims ${json}`, () => open(token, ring), "INT-003");
}

// IV/tag wrong length still CRY-001
{
  const token = mint({ header: H, claims: {}, key, iv: Buffer.alloc(12) });
  const segs = token.split(".");
  segs[2] = encodeSegment(Buffer.alloc(8));
  expectThrow("8-byte iv", () => open(segs.join("."), ring), "CRY-001");
}

console.log(`\nedge suite: ${pass} pass, ${fail} fail`);
process.exit(fail ? 1 : 0);
