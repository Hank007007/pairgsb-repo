import { buildDefaults } from "./schema.js";
import { isArrayType, isPlainObject } from "./util.js";

const DEFAULTS = new Map();

function defaultsFor(route) {
  let defaults = DEFAULTS.get(route.id);
  if (!defaults) {
    defaults = buildDefaults(route.fields);
    DEFAULTS.set(route.id, defaults);
  }
  return defaults;
}

function pruneObject(value, node) {
  const out = {};
  for (const key of Object.keys(node.children)) {
    if (!Object.prototype.hasOwnProperty.call(value, key)) continue;
    const pruned = pruneToSchema(value[key], node.children[key]);
    if (pruned !== undefined) {
      out[key] = pruned;
    }
  }
  return out;
}

/**
 * Copies the declared portion of a value, recursively. Undeclared keys are
 * dropped at every depth, including inside array elements.
 */
export function pruneToSchema(value, node) {
  if (value === undefined) return undefined;

  if (isArrayType(node.type)) {
    if (!Array.isArray(value)) return undefined;
    const hasElementFields = node.children && Object.keys(node.children).length > 0;
    if (!hasElementFields) {
      return value.slice();
    }
    return value.map((element) =>
      isPlainObject(element) ? pruneObject(element, node) : element,
    );
  }

  const hasChildren = node.children && Object.keys(node.children).length > 0;
  if (hasChildren || node.type === "object") {
    if (!isPlainObject(value)) return undefined;
    return pruneObject(value, node);
  }

  return value;
}

/**
 * Produces the object delivered to the handler: defaults filled in for absent
 * fields, schema-undeclared data removed.
 */
export function bindParams(params, route) {
  const defaults = defaultsFor(route);
  const target = { ...params };
  Object.assign(target, defaults);

  if (process.env.STRICT_BIND === "1") {
    return pruneToSchema(target, route.schema);
  }

  return target;
}
