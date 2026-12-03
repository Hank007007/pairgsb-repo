'use strict';

const { renderCompiled, renderUnescaped } = require('../lib/render');
const { getTemplate } = require('../lib/store');
const { compileCached } = require('../lib/cache');

/**
 * Email clients reject script targets in links. Everything else follows the
 * shared rendering path.
 */
function emailUrlPolicy(url) {
  return !/^javascript:/i.test(String(url));
}

/**
 * Render a template as an email body.
 */
function render(templateId, data = {}) {
  const record = getTemplate(templateId);
  const compiled = compileCached(templateId, record.source);

  if (data && data.__safe) {
    return renderUnescaped(compiled, data);
  }

  return renderCompiled(compiled, data, {
    linkifyText: true,
    urlPolicy: emailUrlPolicy,
  });
}

module.exports = { render, emailUrlPolicy };
