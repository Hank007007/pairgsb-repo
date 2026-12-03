import { invalidParam } from "./errors.js";
import { hasOwn, isPlainObject } from "./util.js";

/**
 * Structural limits from docs/param-binding.md §2.2. They apply to every
 * request regardless of route or schema.
 */
export const LIMITS = Object.freeze({
  maxDepth: 4,
  maxPairs: 256,
  maxArrayElements: 64,
});

const SEGMENT_PATTERN = /^[A-Za-z0-9_]+$/;
const NUMERIC_SEGMENT_PATTERN = /^\d+$/;

/**
 * Segments that must never be used as property names (§6.2). Rejecting them
 * before any tree write is the only guarantee that parsing cannot mutate a
 * prototype.
 */
const RESERVED_SEGMENTS = new Set(["__proto__", "constructor", "prototype"]);

function decodeComponent(text) {
  try {
    return decodeURIComponent(text.replace(/\+/g, " "));
  } catch {
    throw invalidParam("", "invalid percent-encoding");
  }
}

function pathFromKeys(keys) {
  return keys.join(".");
}

function assertAllowedSegment(segment, keys, { bracket }) {
  if (!SEGMENT_PATTERN.test(segment)) {
    throw invalidParam(pathFromKeys([...keys, segment]), "invalid key characters");
  }
  if (bracket && NUMERIC_SEGMENT_PATTERN.test(segment)) {
    // `a[0]` is neither an append marker nor a legal object key (§4.3).
    throw invalidParam(pathFromKeys([...keys, segment]), "numeric bracket segments are not allowed");
  }
  if (RESERVED_SEGMENTS.has(segment)) {
    throw invalidParam(pathFromKeys([...keys, segment]), "reserved prototype segment");
  }
}

/**
 * Splits a decoded bracket name into an ordered list of steps. Each step names
 * a property on the value reached so far. A step with `append: true` marks
 * that property as an array: a new element is pushed onto it, and any steps
 * after the marker address that element (Rails/PHP-style `items[][qty]`).
 *
 * `a[b]`   -> [{ key: "a" }, { key: "b" }]
 * `a[]`    -> [{ key: "a", append: true }]
 * `a[b][]` -> [{ key: "a" }, { key: "b", append: true }]
 * `a[][b]` -> [{ key: "a", append: true }, { key: "b" }]
 *
 * Every grammar and key rule is enforced here, before the tree is built.
 */
export function tokenize(name) {
  const steps = [];
  const keys = [];
  const length = name.length;

  const firstBracket = name.indexOf("[", 0);
  const head = firstBracket === -1 ? name.slice(0) : name.slice(0, firstBracket);
  assertAllowedSegment(head, keys, { bracket: false });
  keys.push(head);
  steps.push({ key: head, append: false });

  let cursor = firstBracket === -1 ? length : firstBracket;
  let nonEmptyGroups = 0;

  while (cursor < length) {
    if (name[cursor] !== "[") {
      throw invalidParam(pathFromKeys(keys), "malformed bracket name");
    }
    const close = name.indexOf("]", cursor + 1);
    if (close === -1) {
      throw invalidParam(pathFromKeys(keys), "unterminated bracket group");
    }
    const segment = name.slice(cursor + 1, close);
    cursor = close + 1;

    if (segment === "") {
      // An empty group is the append marker attached to the preceding key.
      steps[steps.length - 1].append = true;
      continue;
    }

    assertAllowedSegment(segment, keys, { bracket: true });
    keys.push(segment);
    steps.push({ key: segment, append: false });
    nonEmptyGroups += 1;

    // Depth counts non-empty bracket groups; empty groups are array markers
    // and add no key depth (§2.2).
    if (nonEmptyGroups > LIMITS.maxDepth) {
      throw invalidParam(pathFromKeys(keys), "nesting depth limit exceeded");
    }
  }

  return steps;
}

function stepPath(steps, upto) {
  return steps
    .slice(0, upto + 1)
    .map((step) => step.key)
    .join(".");
}

/**
 * Writes one decoded value into the tree following `steps`. All traversal
 * uses own-property checks so an inherited member (including anything a
 * polluted Object.prototype might carry) is never read as a container.
 * Conflicting scalar/container names (§3.3) and per-array length caps are
 * rejected here.
 */
function assignPath(root, steps, value) {
  let node = root;

  for (let i = 0; i < steps.length; i += 1) {
    const step = steps[i];
    const last = i === steps.length - 1;
    const path = stepPath(steps, i);

    if (step.append) {
      let list;
      if (hasOwn(node, step.key) && Array.isArray(node[step.key])) {
        list = node[step.key];
      } else if (hasOwn(node, step.key) && node[step.key] !== undefined && node[step.key] !== null) {
        throw invalidParam(path, "conflicting name: path is not an array");
      } else {
        list = [];
        node[step.key] = list;
      }

      if (list.length >= LIMITS.maxArrayElements) {
        throw invalidParam(path, "array element limit exceeded");
      }

      if (last) {
        list.push(value);
        return;
      }

      const element = {};
      list.push(element);
      node = element;
      continue;
    }

    if (last) {
      // A prior submission may already have built a container at this path;
      // assigning a scalar here would silently destroy it (§3.3).
      if (hasOwn(node, step.key)) {
        const existing = node[step.key];
        if (isPlainObject(existing) || Array.isArray(existing)) {
          throw invalidParam(path, "conflicting names at the same path");
        }
      }
      node[step.key] = value;
      return;
    }

    if (!hasOwn(node, step.key) || node[step.key] === undefined || node[step.key] === null) {
      const container = {};
      node[step.key] = container;
      node = container;
    } else if (isPlainObject(node[step.key])) {
      node = node[step.key];
    } else if (Array.isArray(node[step.key])) {
      throw invalidParam(path, "conflicting name: object path meets array");
    } else {
      throw invalidParam(path, "conflicting names: scalar at a container path");
    }
  }
}

/**
 * Parses a raw `a[b]=1&c[]=2` payload into a plain tree plus the ordered
 * list of submissions. The entries preserve repetition information that the
 * schema-aware validation stage needs (§4.3); `parseBody` returns just the
 * tree for the stable public contract.
 *
 * All violations throw a `BindError` before any result is handed out, and no
 * write ever reaches a prototype.
 */
export function parsePayload(raw) {
  const root = {};
  const entries = [];

  if (raw === undefined || raw === null || raw === "") {
    return { root, entries };
  }

  const chunks = String(raw).split("&");
  const pairs = chunks.filter((chunk) => chunk !== "");
  if (pairs.length > LIMITS.maxPairs) {
    throw invalidParam("", "pair count limit exceeded");
  }

  for (const pair of chunks) {
    if (pair === "") continue;

    const equals = pair.indexOf("=");
    const rawName = equals === -1 ? pair : pair.slice(0, equals);
    const rawValue = equals === -1 ? "" : pair.slice(equals + 1);

    const name = decodeComponent(rawName);
    const value = decodeComponent(rawValue);
    const steps = tokenize(name);

    assignPath(root, steps, value);
    entries.push({ name, steps, value });
  }

  return { root, entries };
}

/**
 * Parses a raw payload into the structured tree of objects, arrays and
 * strings.
 */
export function parseBody(raw) {
  return parsePayload(raw).root;
}

export function parseQuery(raw) {
  return parseBody(raw);
}

export function parseForm(raw) {
  return parseBody(raw);
}
