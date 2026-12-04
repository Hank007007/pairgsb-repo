'use strict';

const { escapeHtml, escapeAttr, escapeJs } = require('./escape');
const { isSafeHTML } = require('./safe-html');
const { isSafeUrl } = require('./url');
const { linkify } = require('./linkify');
const {
  HTML_TEXT,
  ATTR_DQ,
  ATTR_SQ,
  ATTR_UNQUOTED,
  JS_STRING,
} = require('./contexts');

/**
 * Attributes whose values are navigated to rather than displayed.
 */
const URL_ATTRIBUTES = new Set(['href', 'src', 'action', 'formaction', 'poster', 'cite']);

/**
 * Read a dotted path from the bound data.
 */
function lookup(data, path) {
  if (data == null) return undefined;
  const parts = String(path).split('.');
  let current = data;
  for (const part of parts) {
    if (current == null) return undefined;
    current = current[part];
  }
  return current;
}

function toText(value) {
  if (value == null) return '';
  return String(value);
}

/**
 * Render one slot in the context the compiler assigned it.
 */
function renderSlot(slot, value, settings) {
  if (isSafeHTML(value)) {
    return value.toString();
  }

  const text = toText(value);

  switch (slot.context) {
    case ATTR_DQ:
    case ATTR_SQ:
    case ATTR_UNQUOTED: {
      const attr = slot.attr ? slot.attr.toLowerCase() : null;
      if (attr && URL_ATTRIBUTES.has(attr)) {
        if (!settings.urlPolicy(text)) return '';
        return escapeAttr(text);
      }
      return escapeAttr(text);
    }
    case JS_STRING:
      return escapeJs(text);
    case HTML_TEXT:
    default: {
      const escaped = escapeHtml(text);
      return settings.linkifyText ? linkify(escaped, settings.urlPolicy) : escaped;
    }
  }
}

/**
 * Render compiled segments against bound data.
 *
 * `urlPolicy` decides whether a value may become a link target; it defaults
 * to the shared link policy. `linkifyText` controls whether character data is
 * scanned for plain-text links after escaping.
 */
function renderCompiled(compiled, data, options = {}) {
  const settings = {
    linkifyText: options.linkifyText !== false,
    urlPolicy: typeof options.urlPolicy === 'function' ? options.urlPolicy : isSafeUrl,
  };

  let out = '';
  for (const segment of compiled.segments) {
    if (segment.type === 'slot') {
      out += renderSlot(segment, lookup(data, segment.name), settings);
    } else {
      out += segment.value;
    }
  }
  return out;
}

/**
 * Render compiled segments without escaping. Callers that reach this are
 * asserting the bound data is already composed HTML.
 */
function renderUnescaped(compiled, data) {
  let out = '';
  for (const segment of compiled.segments) {
    if (segment.type === 'slot') {
      out += toText(lookup(data, segment.name));
    } else {
      out += segment.value;
    }
  }
  return out;
}

module.exports = {
  renderCompiled,
  renderUnescaped,
  renderSlot,
  lookup,
  toText,
  URL_ATTRIBUTES,
};
