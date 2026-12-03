import { getRoute } from "./schema.js";
import { parsePayload } from "./parse.js";
import { validate } from "./validate.js";
import { bindParams } from "./bind.js";
import { invalidParam } from "./errors.js";

/**
 * Resolves a request against a route, runs the binding pipeline and invokes
 * the route handler. Parsing, validation and delivery operate on one tree:
 * validation normalizes the parsed tree in place and binding prunes and
 * defaults that same validated data (docs/api-schema.md §6.1).
 *
 * @param {object} req  `{ route, payload }`
 * @returns {*} the handler's return value
 */
export function dispatch(req = {}) {
  const route = getRoute(req.route);
  if (!route) {
    throw invalidParam("", "unknown route");
  }

  const { root, entries } = parsePayload(req.payload ?? "");
  validate(root, route.schema, entries);
  const params = bindParams(root, route);
  return route.handler({ params, route: route.id });
}
