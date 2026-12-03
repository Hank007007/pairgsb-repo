import test from "node:test";
import assert from "node:assert/strict";

import { parseBody, parseQuery, parseForm } from "../src/parse.js";
import { BindError } from "../src/errors.js";

test("parses a single flat pair", () => {
  assert.deepEqual(parseBody("id=42"), { id: "42" });
});

test("parses several flat pairs", () => {
  assert.deepEqual(parseBody("id=42&name=ada"), { id: "42", name: "ada" });
});

test("parses one level of nesting", () => {
  assert.deepEqual(parseBody("user[nick]=ada"), { user: { nick: "ada" } });
});

test("parses two levels of nesting with alphabetic keys", () => {
  assert.deepEqual(parseBody("user[profile][nick]=ada"), {
    user: { profile: { nick: "ada" } },
  });
});

test("percent-decodes values", () => {
  assert.deepEqual(parseBody("q=a%20b"), { q: "a b" });
});

test("plus signs decode to spaces in values", () => {
  assert.deepEqual(parseBody("q=a+b"), { q: "a b" });
});

test("a name without an equals sign has an empty value", () => {
  assert.deepEqual(parseBody("flag"), { flag: "" });
});

test("an empty payload yields an empty object", () => {
  assert.deepEqual(parseBody(""), {});
});

test("query and form entry points share the parser", () => {
  assert.deepEqual(parseQuery("a[b]=1"), { a: { b: "1" } });
  assert.deepEqual(parseForm("a[b]=1"), { a: { b: "1" } });
});

test("rejects an empty key head", () => {
  assert.throws(() => parseBody("[a]=1"), BindError);
});

test("rejects an unterminated bracket group", () => {
  assert.throws(() => parseBody("a[b=1"), BindError);
});

test("values containing encoded ampersands stay in one pair", () => {
  assert.deepEqual(parseBody("a=1%262").a, "1&2");
});
