import { invalidParam } from "./errors.js";
import { isArrayType, isPlainObject } from "./util.js";

function normalizeScalar(value, type) {
  switch (type) {
    case "string":
      return typeof value === "string" ? value : null;
    case "number":
      if (typeof value === "number") return Number.isFinite(value) ? value : null;
      if (typeof value === "string" && value.trim() !== "" && Number.isFinite(Number(value))) {
        return Number(value);
      }
      return null;
    case "boolean":
      if (typeof value === "boolean") return value;
      if (value === "true") return true;
      if (value === "false") return false;
      return null;
    default:
      return null;
  }
}

function joinPath(base, key) {
  return base ? `${base}.${key}` : key;
}

function checkShape(value, node, path, parent, key) {
  if (value === undefined) return;

  if (isArrayType(node.type)) {
    if (!Array.isArray(value)) {
      throw invalidParam(path, `expected array at ${path} but received ${String(value)}`);
    }
    return;
  }

  const hasChildren = node.children && Object.keys(node.children).length > 0;
  if (hasChildren || node.type === "object") {
    if (!isPlainObject(value)) {
      throw invalidParam(path, `expected object at ${path} but received ${String(value)}`);
    }
    for (const name in value) {
      const child = node.children[name];
      if (!child) continue;
      checkShape(value[name], child, joinPath(path, name), value, name);
    }
    return;
  }

  const normalized = normalizeScalar(value, node.type);
  if (normalized === null) {
    throw invalidParam(
      path,
      `expected ${node.type} at ${path} but received ${String(value)}`,
    );
  }
  if (parent !== undefined && normalized !== value) {
    parent[key] = normalized;
  }
}

/**
 * Validates parsed request data against a compiled route schema. Scalar
 * values are normalized to their declared type on the data that is checked.
 */
export function validate(params, schema) {
  checkShape(params, schema, "", undefined, undefined);
  return params;
}
