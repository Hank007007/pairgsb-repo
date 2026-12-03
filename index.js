'use strict';

const web = require('./integrations/web');
const email = require('./integrations/email');
const preview = require('./integrations/preview');
const store = require('./lib/store');
const cache = require('./lib/cache');
const { compile, classifyContexts } = require('./lib/compile');
const { SafeHTML, safeHtml, isSafeHTML } = require('./lib/safe-html');
const { isSafeUrl } = require('./lib/url');
const { linkify } = require('./lib/linkify');
const { escapeHtml, escapeAttr, escapeJs } = require('./lib/escape');

/**
 * Public surface of the rendering library.
 *
 * The three entry points share the template table, the compiled-template
 * cache and the escape functions. Callers pick the entry point that matches
 * where the output is going.
 */
module.exports = {
  render: web.render,
  renderForWeb: web.render,
  renderForEmail: email.render,
  renderForPreview: preview.render,
  saveTemplate: store.saveTemplate,
  getTemplate: store.getTemplate,
  removeTemplate: store.removeTemplate,
  SafeHTML,
  safeHtml,
  isSafeHTML,
  compile,
  classifyContexts,
  isSafeUrl,
  linkify,
  escapeHtml,
  escapeAttr,
  escapeJs,
  cache,
};
