'use strict';

const { renderCompiled } = require('../lib/render');
const { getTemplate } = require('../lib/store');
const { compileCached } = require('../lib/cache');

/**
 * Render a template as an email body.
 *
 * Email follows the same compiler, escape functions and shared link policy
 * as the page and preview entry points (docs/escaping-model.md section 8).
 */
function render(templateId, data = {}) {
  const record = getTemplate(templateId);
  const compiled = compileCached(templateId, record.source);

  return renderCompiled(compiled, data, { linkifyText: true });
}

module.exports = { render };
