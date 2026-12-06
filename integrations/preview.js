'use strict';

const { renderCompiled } = require('../lib/render');
const { getTemplate } = require('../lib/store');
const { compileCached } = require('../lib/cache');

/**
 * Render a template for the operations preview pane.
 *
 * The preview uses the same compiler, escape functions and shared link
 * policy as the page and email entry points, so the same template and data
 * produce identical output in all three destinations
 * (docs/escaping-model.md section 8).
 */
function render(templateId, data = {}) {
  const record = getTemplate(templateId);
  const compiled = compileCached(templateId, record.source);

  return renderCompiled(compiled, data, { linkifyText: true });
}

module.exports = { render };
