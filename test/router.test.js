import test from "node:test";
import assert from "node:assert/strict";

import { dispatch } from "../src/router.js";
import { BindError } from "../src/errors.js";

function call(route, payload) {
  return dispatch({ route, payload });
}

test("dispatches a scalar field to the handler", () => {
  const out = call("session.login", "username=ada&password=secret");
  assert.equal(out.ok, true);
  assert.equal(out.params.username, "ada");
  assert.equal(out.params.password, "secret");
});

test("applies a scalar default", () => {
  const out = call("session.login", "username=ada&password=secret");
  assert.equal(out.params.remember, false);
});

test("delivers a declared nested field", () => {
  const out = call("user.create", "user[nick]=ada&user[email]=ada@example.com");
  assert.equal(out.params.user.nick, "ada");
  assert.equal(out.params.user.email, "ada@example.com");
});

test("delivers defaults for absent nested fields", () => {
  const out = call("user.prefs", "");
  assert.equal(out.params.user.profile.theme, "light");
  assert.equal(out.params.user.profile.locale, "en");
});

test("delivers a scalar field with a plain value", () => {
  const out = call("search", "q=shoes");
  assert.equal(out.params.q, "shoes");
});

test("rejects a non-numeric value for a numeric field", () => {
  assert.throws(
    () => call("search", "q=shoes&page=abc"),
    (err) => err instanceof BindError && err.code === "INVALID_PARAM",
  );
});

test("rejects a nested value where a scalar is declared", () => {
  assert.throws(
    () => call("user.create", "user[nick][first]=ada"),
    (err) => err instanceof BindError && err.code === "INVALID_PARAM",
  );
});

test("an unknown route is rejected", () => {
  assert.throws(() => dispatch({ route: "nope", payload: "" }), BindError);
});

test("response projection carries the code and the offending path", () => {
  assert.throws(
    () => call("search", "q=shoes&page=abc"),
    (err) => err.code === "INVALID_PARAM" && err.path === "page",
  );
});
