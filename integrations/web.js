'use strict';

const { renderCompiled, renderUnescaped } = require('../lib/render');
const { getTemplate } = require('../lib/store');
const { compileCached } = require('../lib/cache');

/**
 * Render a template for an operations console page fragment.
 *
 * The fragment is inserted into the console shell as-is. Template text is
 * literal markup; bound data is escaped according to the context each
 * placeholder occupies.
 */
function render(templateId, data = {}) {
  const record = getTemplate(templateId);
  const compiled = compileCached(templateId, record.source);

  if (data && data.__safe) {
    return renderUnescaped(compiled, data);
  }

  return renderCompiled(compiled, data, { linkifyText: true });
}

module.exports = { render };
