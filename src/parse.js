import { invalidParam } from "./errors.js";

const SEGMENT = /^[A-Za-z0-9_]+$/;

function decodeComponent(text) {
  try {
    return decodeURIComponent(text.replace(/\+/g, " "));
  } catch {
    throw invalidParam("", "undecodable component");
  }
}

/**
 * Splits a bracket name into an ordered list of steps. Each step names a
 * property on the value reached so far. A step marked `append` means that
 * property is an array: a new element is pushed onto it, and any following
 * steps address that element.
 *
 * `a[b]`   -> [{a}, {b}]
 * `a[]`    -> [{a, append}]
 * `a[b][]` -> [{a}, {b, append}]
 * `a[][b]` -> [{a, append}, {b}]
 */
export function tokenize(name) {
  const open = name.indexOf("[");
  const head = open === -1 ? name : name.slice(0, open);
  if (!SEGMENT.test(head)) {
    throw invalidParam("", "invalid key");
  }

  const steps = [{ key: head, append: false }];
  let cursor = open === -1 ? name.length : open;

  while (cursor < name.length) {
    if (name[cursor] !== "[") {
      throw invalidParam("", "malformed name");
    }
    const close = name.indexOf("]", cursor + 1);
    if (close === -1) {
      throw invalidParam("", "unterminated group");
    }
    const segment = name.slice(cursor + 1, close);
    cursor = close + 1;

    if (segment === "") {
      steps[steps.length - 1].append = true;
      continue;
    }

    if (!SEGMENT.test(segment)) {
      throw invalidParam("", "invalid key");
    }
    steps.push({ key: segment, append: false });
  }

  return steps;
}

function assignPath(root, steps, value) {
  let node = root;

  for (let i = 0; i < steps.length; i += 1) {
    const step = steps[i];
    const last = i === steps.length - 1;

    if (step.append) {
      let list = node[step.key];
      if (!Array.isArray(list)) {
        list = [];
        node[step.key] = list;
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
      node[step.key] = value;
      return;
    }

    node = node[step.key] || (node[step.key] = {});
  }
}

/**
 * Parses a raw `a[b]=1&c[]=2` payload into a tree of objects, arrays and
 * strings.
 */
export function parseBody(raw) {
  const result = {};
  if (raw === undefined || raw === null || raw === "") {
    return result;
  }

  const pairs = String(raw).split("&");
  for (const pair of pairs) {
    if (pair === "") continue;

    const eq = pair.indexOf("=");
    const rawName = eq === -1 ? pair : pair.slice(0, eq);
    const rawValue = eq === -1 ? "" : pair.slice(eq + 1);

    const name = decodeComponent(rawName);
    const value = decodeComponent(rawValue);

    const steps = tokenize(name);
    assignPath(result, steps, value);
  }

  return result;
}

export function parseQuery(raw) {
  return parseBody(raw);
}

export function parseForm(raw) {
  return parseBody(raw);
}
