import test from "node:test";
import assert from "node:assert/strict";

import {
  BindError,
  bindParams,
  dispatch,
  getRoute,
  parseBody,
  parsePayload,
  toResponse,
} from "../src/index.js";

function expectInvalidParam(fn, path) {
  try {
    fn();
  } catch (err) {
    assert.ok(err instanceof BindError, `expected BindError but got ${err}`);
    assert.equal(err.code, "INVALID_PARAM");
    if (path !== undefined) {
      assert.equal(err.path, path);
    }
    return err;
  }
  assert.fail("expected the request to be rejected with INVALID_PARAM");
}

test("C1 constructor[prototype] cannot pollute Object.prototype", () => {
  expectInvalidParam(
    () => dispatch({ route: "user.create", payload: "constructor[prototype][polluted]=1" }),
    "constructor",
  );
  assert.equal({}.polluted, undefined);
  assert.equal(Object.prototype.polluted, undefined);
});

test("C2 a[__proto__][x] cannot write the prototype", () => {
  expectInvalidParam(
    () => dispatch({ route: "user.create", payload: "a[__proto__][x]=1&user[nick]=ada" }),
    "a.__proto__",
  );
  assert.equal({}.x, undefined);
  assert.equal(Object.prototype.x, undefined);
});

test("reserved segments are rejected at any depth, including encoded", () => {
  const payloads = [
    "constructor=1",
    "prototype=1",
    "__proto__=1",
    "a[b][constructor][prototype][x]=1",
    "a[prototype][z]=1",
    "constructor%5Bprototype%5D%5Bp%5D=1",
  ];
  for (const payload of payloads) {
    expectInvalidParam(() => parseBody(payload));
  }
});

test("C3 nesting depth boundary is 4 groups", () => {
  assert.deepEqual(parseBody("a[b][c][d][e]=1"), {
    a: { b: { c: { d: { e: "1" } } } },
  });
  assert.doesNotThrow(() => parseBody("a[b][c][d][e][]=1"));
  expectInvalidParam(() => parseBody("a[b][c][d][e][f]=1"), "a.b.c.d.e.f");
});

test("deeply nested input is rejected without stack overflow", () => {
  const deep = `a${"[b]".repeat(100000)}=1`;
  expectInvalidParam(() => parseBody(deep));
});

test("C4 pair count boundary is 256 pairs", () => {
  const within = Array.from({ length: 256 }, (_, index) => `k${index}=v`).join("&");
  assert.equal(Object.keys(parseBody(within)).length, 256);

  const over = Array.from({ length: 257 }, (_, index) => `k${index}=v`).join("&");
  expectInvalidParam(() => parseBody(over));
});

test("C5 array length boundary is 64 elements", () => {
  const within = Array.from({ length: 64 }, (_, index) => `user[roles][]=r${index}`).join("&");
  assert.equal(parseBody(within).user.roles.length, 64);

  const over = Array.from({ length: 65 }, (_, index) => `user[roles][]=r${index}`).join("&");
  expectInvalidParam(() => parseBody(over), "user.roles");
});

test("C6 numeric bracket segments are rejected during parsing", () => {
  expectInvalidParam(() => parseBody("user[roles][0]=x"), "user.roles.0");
  expectInvalidParam(() => parseBody("a[123]=x"), "a.123");
});

test("illegal key characters reject the whole request", () => {
  const payloads = [
    "a-b=1",
    "a[b-c]=1",
    "a[b c]=1",
    "[a]=1",
    "a[b=1",
    "a[b[c]=1",
    "a]=1",
    "a[b]c=1",
  ];
  for (const payload of payloads) {
    expectInvalidParam(() => parseBody(payload));
  }
});

test("section 3.3 conflicting scalar/container names are rejected in any order", () => {
  expectInvalidParam(() => parseBody("a=1&a[b]=2"));
  expectInvalidParam(() => parseBody("a[b]=2&a=1"));
  expectInvalidParam(() => parseBody("a=1&a[]=2"));
  expectInvalidParam(() => parseBody("a[b]=1&a[]=2"));
  expectInvalidParam(() => parseBody("a[]=2&a[b]=1"));
});

test("C7 repeated scalar declared fields are rejected through dispatch", () => {
  expectInvalidParam(
    () => dispatch({ route: "user.create", payload: "user[nick]=1&user[nick]=2" }),
    "user.nick",
  );
  expectInvalidParam(
    () => dispatch({ route: "search", payload: "q=x&page=1&page=2" }),
    "page",
  );
});

test("section 4.3 repeated array fields are collected in payload order", () => {
  const bare = dispatch({
    route: "user.create",
    payload: "user[nick]=ada&user[roles]=admin&user[roles]=editor",
  });
  assert.deepEqual(bare.params.user.roles, ["admin", "editor"]);

  const marked = dispatch({
    route: "user.create",
    payload: "user[nick]=ada&user[roles][]=admin&user[roles][]=editor",
  });
  assert.deepEqual(marked.params.user.roles, ["admin", "editor"]);
});

test("repeated undeclared names are ignored", () => {
  const out = dispatch({ route: "search", payload: "foo=1&foo=2&q=shoes" });
  assert.deepEqual(out.params, { q: "shoes" });
});

test("parsePayload preserves ordered submission entries", () => {
  const { root, entries } = parsePayload("user[nick]=1&user[nick]=2");
  assert.equal(entries.length, 2);
  assert.deepEqual(root, { user: { nick: "2" } });
  assert.deepEqual(entries.map((entry) => entry.value), ["1", "2"]);
});

test("C8 object-array elements are validated recursively with schema paths", () => {
  expectInvalidParam(
    () =>
      dispatch({
        route: "order.submit",
        payload: "order[id]=o1&order[items][][sku]=a&order[items][][qty]=boom",
      }),
    "order.items.qty",
  );

  const out = dispatch({
    route: "order.submit",
    payload: "order[id]=o1&order[items][][sku]=a&order[items][][qty]=2",
  });
  assert.equal(out.params.order.items[1].qty, 2);
  assert.equal(typeof out.params.order.items[1].qty, "number");
  assert.equal(out.params.note, "");
});

test("C9 inherited prototype keys are never treated as submitted data", () => {
  Object.prototype.sneaky = "from-prototype";
  try {
    const out = dispatch({ route: "search", payload: "q=shoes" });
    assert.deepEqual(out.params, { q: "shoes" });
  } finally {
    delete Object.prototype.sneaky;
  }
  assert.equal({}.sneaky, undefined);
});

test("C9b polluted schema-ish prototype names do not inject delivered fields", () => {
  Object.prototype.page = "7";
  try {
    const out = dispatch({ route: "search", payload: "q=shoes" });
    assert.deepEqual(Object.keys(out.params), ["q"]);
    assert.equal(Object.prototype.hasOwnProperty.call(out.params, "page"), false);
    assert.equal(JSON.stringify(out.params), JSON.stringify({ q: "shoes" }));
  } finally {
    delete Object.prototype.page;
  }
});

test("C10 undeclared fields are removed at top level and nested containers", () => {
  const out = dispatch({
    route: "search",
    payload: "q=x&user[secret]=s3cr3t&filters[tag]=a&filters[tags][]=t",
  });
  assert.deepEqual(out.params, { q: "x", filters: { tags: ["t"] } });
  assert.equal(JSON.stringify(out.params).includes("s3cr3t"), false);
});

test("C10b undeclared keys inside array elements are pruned", () => {
  const bound = bindParams(
    { order: { id: "o1", items: [{ sku: "a", secret: "leak", qty: 2 }] } },
    getRoute("order.submit"),
  );
  assert.deepEqual(bound.order.items, [{ sku: "a", qty: 2 }]);
  assert.equal(JSON.stringify(bound).includes("leak"), false);
});

test("user.create delivers exactly the declared fields with normalized age", () => {
  const out = dispatch({
    route: "user.create",
    payload:
      "user[nick]=ada&user[email]=a@example.com&user[age]=30&user[roles][]=a&user[roles][]=b&user[evil]=x&extra=1",
  });
  assert.deepEqual(out.params, {
    user: { nick: "ada", email: "a@example.com", age: 30, roles: ["a", "b"] },
  });
});

test("C11 defaults are materialized per request and submitted values win", () => {
  const dark = dispatch({ route: "user.prefs", payload: "user[profile][theme]=dark" });
  assert.deepEqual(dark.params.user.profile, { theme: "dark", locale: "en" });
  assert.deepEqual(dark.params.user.tags, []);

  const first = dispatch({ route: "user.prefs", payload: "" });
  first.params.user.profile.theme = "mutated";
  first.params.user.tags.push("pushed");

  const second = dispatch({ route: "user.prefs", payload: "" });
  assert.deepEqual(second.params.user.profile, { theme: "light", locale: "en" });
  assert.deepEqual(second.params.user.tags, []);

  const tagsDefault = getRoute("user.prefs").fields.find(
    (field) => field.path === "user.tags",
  ).default;
  assert.deepEqual(tagsDefault, []);
  assert.equal(tagsDefault.length, 0);
});

test("scalar normalization covers number and boolean declarations", () => {
  const login = dispatch({
    route: "session.login",
    payload: "username=ada&password=p&remember=true",
  });
  assert.equal(login.params.remember, true);

  const prefs = dispatch({ route: "user.prefs", payload: "" });
  assert.equal(prefs.params.user.profile.locale, "en");

  expectInvalidParam(
    () => dispatch({ route: "session.login", payload: "username=u&password=p&remember=yes" }),
    "remember",
  );
  expectInvalidParam(
    () => dispatch({ route: "user.create", payload: "user[nick]=a&user[age]=abc" }),
    "user.age",
  );
});

test("explicitly submitted empty string is supplied for a string field", () => {
  const out = dispatch({ route: "user.create", payload: "user[nick]=" });
  assert.equal(out.params.user.nick, "");
});

test("C12 error projection has exactly code and path and never echoes values", () => {
  let error;
  try {
    dispatch({
      route: "session.login",
      payload: "username=ada&password[]=hunter2&password[]=again",
    });
  } catch (caught) {
    error = caught;
  }
  const response = toResponse(error);
  assert.deepEqual(Object.keys(response).sort(), ["code", "path"]);
  assert.equal(response.code, "INVALID_PARAM");
  assert.equal(response.path, "password");
  assert.equal(JSON.stringify(response).includes("hunter2"), false);
  assert.equal(JSON.stringify(response).includes("again"), false);

  const pageError = expectInvalidParam(
    () => dispatch({ route: "search", payload: "q=x&page=abc" }),
    "page",
  );
  assert.deepEqual(toResponse(pageError), { code: "INVALID_PARAM", path: "page" });
});

test("C13 validated normalization is the data delivered to the handler", () => {
  const out = dispatch({ route: "search", payload: "q=x&page=2" });
  assert.equal(out.params.page, 2);
  assert.equal(typeof out.params.page, "number");
});

test("percent-decoded bracket names and values", () => {
  assert.deepEqual(parseBody("user%5Bnick%5D=ada"), { user: { nick: "ada" } });
  assert.equal(parseBody("q=a%20b").q, "a b");
});

test("unknown route yields the uniform projection", () => {
  const error = expectInvalidParam(() => dispatch({ route: "nope", payload: "" }), "");
  assert.deepEqual(toResponse(error), { code: "INVALID_PARAM", path: "" });
});

test("dirty payloads leave no new own names on Object.prototype", () => {
  const before = new Set(Object.getOwnPropertyNames(Object.prototype));
  const dirty = [
    "constructor[prototype][polluted]=1",
    "a[__proto__][x]=1",
    "a[b][constructor][prototype][x]=1",
    "a[b][c][d][e][f]=1",
    "user[roles][0]=x",
  ];
  for (const payload of dirty) {
    assert.throws(() => parseBody(payload), BindError);
  }
  const added = Object.getOwnPropertyNames(Object.prototype).filter(
    (name) => !before.has(name),
  );
  assert.deepEqual(added, []);
});
