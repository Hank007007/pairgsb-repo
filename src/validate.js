import { invalidParam } from "./errors.js";
import { elementType, hasOwn, isArrayType, isPlainObject } from "./util.js";

function normalizeScalar(value, type) {
  switch (type) {
    case "string":
      return typeof value === "string" ? value : null;
    case "number":
      if (typeof value === "number") {
        return Number.isFinite(value) ? value : null;
      }
      if (
        typeof value === "string" &&
        value.trim() !== "" &&
        Number.isFinite(Number(value))
      ) {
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

/**
 * Resolves repeated bare names against the route schema (docs/param-binding.md
 * §4.3). Names carrying an `[]` marker already build arrays in the tree and
 * each marker occurrence addresses its own element, so they are not collapsed
 * here. For repeated plain names at one path:
 * - a declared array field collects every value in payload order;
 * - a declared scalar field rejects the request;
 * - an undeclared path is left alone (it is pruned during binding).
 */
function resolveRepetitions(root, schema, entries) {
  const groups = new Map();

  for (const entry of entries) {
    if (entry.steps.some((step) => step.append)) continue;
    const keys = entry.steps.map((step) => step.key);
    const key = keys.join(".");
    let group = groups.get(key);
    if (!group) {
      group = { keys, values: [] };
      groups.set(key, group);
    }
    group.values.push(entry.value);
  }

  for (const group of groups.values()) {
    if (group.values.length < 2) continue;

    let node = schema;
    let matched = true;
    for (const key of group.keys) {
      if (!node || !hasOwn(node.children, key)) {
        matched = false;
        break;
      }
      node = node.children[key];
    }
    if (!matched) continue;

    const schemaPath = group.keys.join(".");
    if (isArrayType(node.type)) {
      setPath(root, group.keys, group.values);
    } else if (node.type === "string" || node.type === "number" || node.type === "boolean") {
      throw invalidParam(schemaPath, "repeated submission for a scalar field");
    }
  }
}

function setPath(root, keys, value) {
  let node = root;
  for (let i = 0; i < keys.length - 1; i += 1) {
    const key = keys[i];
    if (!isPlainObject(node[key])) {
      node[key] = {};
    }
    node = node[key];
  }
  node[keys[keys.length - 1]] = value;
}

/**
 * Validates an object node's own enumerable fields against its schema node.
 * Only own keys of the submitted tree are visited, so data inherited from a
 * prototype is never treated as submitted data (§6.4).
 */
function validateObject(value, node, path) {
  if (!isPlainObject(value)) {
    throw invalidParam(path, "expected an object");
  }

  for (const key of Object.keys(value)) {
    if (!hasOwn(node.children, key)) continue;
    const child = node.children[key];
    const childPath = joinPath(path, key);
    value[key] = validateNode(value[key], child, childPath);
  }
  return value;
}

/**
 * Validates one value against a compiled schema node, normalizing present
 * scalars in place on the same tree that delivery will use (§6.1). Returns
 * the (possibly normalized) value so callers can write it back.
 */
function validateNode(value, node, path) {
  if (value === undefined) return value;

  if (isArrayType(node.type)) {
    if (!Array.isArray(value)) {
      throw invalidParam(path, "expected an array");
    }

    const elemType = elementType(node.type);
    for (let index = 0; index < value.length; index += 1) {
      const element = value[index];
      if (elemType === "object") {
        // object[]: each element is a container validated against the child
        // paths declared on the array node (§6.3).
        validateObject(element, node, path);
      } else if (isArrayType(elemType)) {
        // array of arrays: validate one level deeper.
        const innerNode = { type: elemType, children: {} };
        value[index] = validateNode(element, innerNode, path);
      } else {
        const normalized = normalizeScalar(element, elemType);
        if (normalized === null) {
          throw invalidParam(path, `invalid ${elemType} element`);
        }
        value[index] = normalized;
      }
    }
    return value;
  }

  const hasChildren = node.children && Object.keys(node.children).length > 0;
  if (hasChildren || node.type === "object") {
    return validateObject(value, node, path);
  }

  const normalized = normalizeScalar(value, node.type);
  if (normalized === null) {
    throw invalidParam(path, `expected ${node.type}`);
  }
  return normalized;
}

/**
 * Validates parsed request data against a compiled route schema. When the
 * parser's submission entries are supplied, schema-dependent repetition is
 * resolved first. Scalar values are normalized on the checked tree.
 */
export function validate(params, schema, entries) {
  if (entries) {
    resolveRepetitions(params, schema, entries);
  }
  validateObject(params, schema, "");
  return params;
}
