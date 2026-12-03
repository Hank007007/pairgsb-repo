import { getRoute } from "./schema.js";
import { parseBody } from "./parse.js";
import { validate } from "./validate.js";
import { bindParams } from "./bind.js";
import { invalidParam } from "./errors.js";

/**
 * Resolves a request against a route, runs the binding pipeline and invokes
 * the route handler.
 *
 * @param {object} req  `{ route, payload }`
 * @returns {*} the handler's return value
 */
export function dispatch(req) {
  const route = getRoute(req.route);
  if (!route) {
    throw invalidParam("", "unknown route");
  }

  const params = parseBody(req.payload ?? "");
  const copy = structuredClone(params);

  validate(copy, route.schema);

  const bound = bindParams(params, route);
  return route.handler({ params: bound, route: route.id });
}
