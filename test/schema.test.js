import test from "node:test";
import assert from "node:assert/strict";

import { buildDefaults, getRoute } from "../src/schema.js";
import { validate } from "../src/validate.js";
import { BindError } from "../src/errors.js";

test("compiles a route table with handlers", () => {
  const route = getRoute("user.create");
  assert.equal(route.id, "user.create");
  assert.equal(typeof route.handler, "function");
  assert.ok(route.schema.children.user);
});

test("collects declared defaults", () => {
  const defaults = buildDefaults(getRoute("user.prefs").fields);
  assert.deepEqual(defaults, { user: { profile: { theme: "light", locale: "en" }, tags: [] } });
});

test("accepts data matching the schema", () => {
  const route = getRoute("search");
  assert.doesNotThrow(() => validate({ q: "shoes", page: "2" }, route.schema));
});

test("rejects a mismatched scalar type", () => {
  const route = getRoute("search");
  assert.throws(() => validate({ q: "shoes", page: "abc" }, route.schema), BindError);
});

test("ignores values at undeclared top-level paths", () => {
  const route = getRoute("search");
  assert.doesNotThrow(() => validate({ q: "shoes", unrelated: "x" }, route.schema));
});
