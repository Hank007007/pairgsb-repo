'use strict';

const { compile } = require('./compile');
const { CompileError } = require('./errors');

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
 * Return the compiled form for a template id, compiling on first use. A
 * cached compilation is reused only when it was produced from the exact
 * current template source; editing a template therefore always recompiles,
 * including its context assignments (docs/escaping-model.md section 9.2).
 * Compile errors are annotated with the template id so callers can report
 * them to the author (section 9.3).
 */
function compileCached(templateId, template) {
  const hit = get(templateId);
  if (hit && hit.template === template) {
    return hit;
  }
  let compiled;
  try {
    compiled = compile(template);
  } catch (error) {
    if (error instanceof CompileError) {
      throw new CompileError(`template "${templateId}": ${error.message}`, error.position);
    }
    throw error;
  }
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
