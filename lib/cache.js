'use strict';

const { compile } = require('./compile');

/**
 * Compiled-template cache.
 *
 * Templates are looked up by id. The compiled form produced for an id is
 * reused on later renders of that id.
 */
const store = new Map();

function get(templateId) {
  return store.get(templateId) || null;
}

function set(templateId, compiled) {
  store.set(templateId, compiled);
  return compiled;
}

/**
 * Return the compiled form for a template id, compiling on first use.
 */
function compileCached(templateId, template) {
  const hit = get(templateId);
  if (hit) {
    return hit;
  }
  const compiled = compile(template);
  set(templateId, compiled);
  return compiled;
}

function invalidate(templateId) {
  return store.delete(templateId);
}

function clear() {
  store.clear();
}

function size() {
  return store.size;
}

module.exports = {
  get,
  set,
  compileCached,
  invalidate,
  clear,
  size,
};
