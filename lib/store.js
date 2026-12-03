'use strict';

/**
 * In-memory template table. The operations console writes templates here and
 * the rendering entry points read them by id.
 *
 * Every write bumps the version so callers can tell one edit from the next.
 */
const templates = new Map();

function saveTemplate(id, source) {
  if (typeof id !== 'string' || id === '') {
    throw new TypeError('template id must be a non-empty string');
  }
  if (typeof source !== 'string') {
    throw new TypeError('template source must be a string');
  }
  const previous = templates.get(id);
  const version = previous ? previous.version + 1 : 1;
  const record = { id, source, version };
  templates.set(id, record);
  return record;
}

function getTemplate(id) {
  const record = templates.get(id);
  if (!record) {
    throw new Error(`unknown template: ${id}`);
  }
  return record;
}

function hasTemplate(id) {
  return templates.has(id);
}

function listTemplates() {
  return Array.from(templates.values(), (record) => ({ ...record }));
}

function removeTemplate(id) {
  return templates.delete(id);
}

function clearTemplates() {
  templates.clear();
}

module.exports = {
  saveTemplate,
  getTemplate,
  hasTemplate,
  listTemplates,
  removeTemplate,
  clearTemplates,
};
