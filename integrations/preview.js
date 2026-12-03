'use strict';

const { getTemplate } = require('../lib/store');
const { compileCached } = require('../lib/cache');
const { lookup } = require('../lib/render');
const { escapeHtml, escapeAttr, escapeJs } = require('../lib/escape');
const { linkify } = require('../lib/linkify');
const { isSafeHTML } = require('../lib/safe-html');
const {
  HTML_TEXT,
  ATTR_DQ,
  ATTR_SQ,
  ATTR_UNQUOTED,
  JS_STRING,
} = require('../lib/contexts');

const URL_ATTRIBUTES = new Set(['href', 'src', 'action', 'formaction', 'poster', 'cite']);

function toText(value) {
  if (value == null) return '';
  return String(value);
}

/**
 * Preview rendering. Operators use the pane to check a template before it is
 * published, so it renders the same segments the page will use.
 */
function renderSegments(compiled, data) {
  let out = '';
  for (const segment of compiled.segments) {
    if (segment.type !== 'slot') {
      out += segment.value;
      continue;
    }

    const value = lookup(data, segment.name);
    if (isSafeHTML(value)) {
      out += value.toString();
      continue;
    }

    const text = toText(value);
    switch (segment.context) {
      case ATTR_DQ:
      case ATTR_SQ:
      case ATTR_UNQUOTED: {
        const attr = segment.attr ? segment.attr.toLowerCase() : null;
        if (attr && URL_ATTRIBUTES.has(attr)) {
          out += text;
          break;
        }
        out += escapeAttr(text);
        break;
      }
      case JS_STRING:
        out += escapeJs(text);
        break;
      case HTML_TEXT:
      default:
        out += linkify(escapeHtml(text));
        break;
    }
  }
  return out;
}

/**
 * Render a template for the operations preview pane.
 */
function render(templateId, data = {}) {
  const record = getTemplate(templateId);
  const compiled = compileCached(templateId, record.source);

  if (data && data.__safe) {
    let out = '';
    for (const segment of compiled.segments) {
      out += segment.type === 'slot' ? toText(lookup(data, segment.name)) : segment.value;
    }
    return out;
  }

  return renderSegments(compiled, data);
}

module.exports = { render };
