import test from "node:test";
import assert from "node:assert/strict";

import { bindParams } from "../src/bind.js";
import { getRoute } from "../src/schema.js";
import { parseBody } from "../src/parse.js";

test("fills a declared scalar default", () => {
  const route = getRoute("session.login");
  const bound = bindParams(parseBody("username=ada&password=x"), route);
  assert.equal(bound.remember, false);
});

test("keeps submitted values", () => {
  const route = getRoute("session.login");
  const bound = bindParams(parseBody("username=ada&password=x"), route);
  assert.equal(bound.username, "ada");
});

test("does not add a value for an absent field without a default", () => {
  const route = getRoute("search");
  const bound = bindParams(parseBody("q=shoes"), route);
  assert.equal(Object.prototype.hasOwnProperty.call(bound, "page"), false);
});
