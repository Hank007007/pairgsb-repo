/**
 * Route table.
 *
 * A route declares the fields it accepts as dotted paths with a type and an
 * optional default. The handler receives a single `ctx` object whose `params`
 * property holds the bound request parameters. This module is data: it holds
 * no request logic.
 */

function echo(ctx) {
  return { ok: true, params: ctx.params };
}

const routeList = [
  {
    id: "user.create",
    fields: [
      { path: "user.nick", type: "string" },
      { path: "user.email", type: "string" },
      { path: "user.age", type: "number" },
      { path: "user.roles", type: "string[]" },
    ],
    handler: echo,
  },
  {
    id: "user.prefs",
    fields: [
      { path: "user.profile.theme", type: "string", default: "light" },
      { path: "user.profile.locale", type: "string", default: "en" },
      { path: "user.tags", type: "string[]", default: [] },
    ],
    handler: echo,
  },
  {
    id: "order.submit",
    fields: [
      { path: "order.id", type: "string" },
      { path: "order.items", type: "object[]" },
      { path: "order.items.sku", type: "string" },
      { path: "order.items.qty", type: "number" },
      { path: "note", type: "string", default: "" },
    ],
    handler: echo,
  },
  {
    id: "session.login",
    fields: [
      { path: "username", type: "string" },
      { path: "password", type: "string" },
      { path: "remember", type: "boolean", default: false },
    ],
    handler: echo,
  },
  {
    id: "search",
    fields: [
      { path: "q", type: "string" },
      { path: "page", type: "number" },
      { path: "filters", type: "object" },
      { path: "filters.tags", type: "string[]" },
    ],
    handler: echo,
  },
];

function compile(fields) {
  const root = { children: {}, type: "object", field: null };
  for (const field of fields) {
    const parts = field.path.split(".");
    let node = root;
    for (let i = 0; i < parts.length; i += 1) {
      const name = parts[i];
      let child = node.children[name];
      if (!child) {
        child = { children: {}, type: "object", field: null };
        node.children[name] = child;
      }
      if (i === parts.length - 1) {
        child.field = field;
        child.type = field.type;
      }
      node = child;
    }
  }
  return root;
}

/**
 * Builds a fresh defaults tree for one request. Mutable default values (for
 * example the `[]` default of `user.tags`) are copied so the route definition
 * and its literal defaults are never shared with or mutated by a request
 * (docs/api-schema.md §5.3).
 */
export function buildDefaults(fields) {
  const out = {};
  for (const field of fields) {
    if (!Object.prototype.hasOwnProperty.call(field, "default")) continue;
    const parts = field.path.split(".");
    let node = out;
    for (let i = 0; i < parts.length - 1; i += 1) {
      const name = parts[i];
      if (
        typeof node[name] !== "object" ||
        node[name] === null ||
        Array.isArray(node[name])
      ) {
        node[name] = {};
      }
      node = node[name];
    }
    const defaultValue = field.default;
    node[parts[parts.length - 1]] =
      defaultValue !== null && typeof defaultValue === "object"
        ? structuredClone(defaultValue)
        : defaultValue;
  }
  return out;
}

export const ROUTES = {};

for (const route of routeList) {
  ROUTES[route.id] = {
    id: route.id,
    fields: route.fields,
    schema: compile(route.fields),
    handler: route.handler,
  };
}

export function getRoute(id) {
  return ROUTES[id];
}

export function listRoutes() {
  return Object.keys(ROUTES);
}
