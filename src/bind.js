import { buildDefaults } from "./schema.js";
import { elementType, isArrayType, isPlainObject, hasOwn } from "./util.js";

function pruneObject(value, node) {
  const out = {};
  for (const key of Object.keys(node.children)) {
    if (!hasOwn(value, key)) continue;
    const pruned = pruneToSchema(value[key], node.children[key]);
    if (pruned !== undefined) {
      out[key] = pruned;
    }
  }
  return out;
}

/**
 * Copies the schema-declared portion of a value, recursively. Undeclared keys
 * are dropped at every depth, including inside array elements and nested
 * containers (docs/api-schema.md §5.4).
 */
export function pruneToSchema(value, node) {
  if (value === undefined || value === null) return undefined;

  if (isArrayType(node.type)) {
    if (!Array.isArray(value)) return undefined;
    const elemType = elementType(node.type);
    if (elemType === "object" && Object.keys(node.children).length > 0) {
      return value.map((element) =>
        isPlainObject(element) ? pruneObject(element, node) : element,
      );
    }
    if (isArrayType(elemType)) {
      return value.map((element) => (Array.isArray(element) ? element.slice() : element));
    }
    return value.slice();
  }

  const hasChildren = node.children && Object.keys(node.children).length > 0;
  if (hasChildren || node.type === "object") {
    if (!isPlainObject(value)) return undefined;
    return pruneObject(value, node);
  }

  return value;
}

/**
 * Fills absent declared paths from a fresh per-request defaults tree. Values
 * already present in the pruned request always win; an explicitly submitted
 * empty value is present and therefore kept (§5.3).
 */
function applyDefaults(delivered, defaults) {
  for (const key of Object.keys(defaults)) {
    if (!hasOwn(delivered, key)) {
      delivered[key] = defaults[key];
    } else if (isPlainObject(delivered[key]) && isPlainObject(defaults[key])) {
      applyDefaults(delivered[key], defaults[key]);
    }
  }
  return delivered;
}

/**
 * Produces the object delivered to the handler: schema-undeclared data is
 * removed at every depth and defaults are materialized fresh for this request
 * so handler-side mutation can never leak to another request (§5.3).
 */
export function bindParams(params, route) {
  const pruned = pruneToSchema(params, route.schema);
  const delivered = isPlainObject(pruned) ? pruned : {};
  const defaults = buildDefaults(route.fields);
  return applyDefaults(delivered, defaults);
}
