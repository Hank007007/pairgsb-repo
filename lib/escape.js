'use strict';

/**
 * Escaping primitives for the contexts the compiler distinguishes.
 *
 * Each function returns a plain string. Whether a value may bypass escaping
 * is decided by the renderer before it calls one of these; none of them
 * inspect SafeHTML.
 */

const HTML_ESCAPE_MAP = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};

const HTML_MARKUP_CHARACTERS = /[&<>"']/g;

/**
 * Escape a value for use where character data is allowed.
 */
function escapeHtml(value) {
  return String(value).replace(HTML_MARKUP_CHARACTERS, (ch) => HTML_ESCAPE_MAP[ch]);
}

/**
 * Escape a value for use inside a quoted attribute value. Both quote
 * characters are escaped together with &, < and >, so the value cannot
 * terminate the attribute or introduce a new attribute or tag
 * (docs/escaping-model.md section 3.3).
 */
function escapeAttr(value) {
  return String(value).replace(HTML_MARKUP_CHARACTERS, (ch) => HTML_ESCAPE_MAP[ch]);
}

/**
 * Escape a value for use inside a JavaScript string literal in a <script>
 * element. The backslash is escaped first so the escapes inserted for the
 * quote characters are not re-escaped. The "</" sequence is neutralised so
 * the value cannot close the surrounding script block, and U+2028/U+2029
 * are escaped because they terminate JavaScript string literals
 * (docs/escaping-model.md section 5.1).
 */
function escapeJs(value) {
  return String(value)
    .replace(/\\/g, '\\\\')
    .replace(/'/g, "\\'")
    .replace(/"/g, '\\"')
    .replace(/<\//g, '<\\/')
    .replace(/\u2028/g, '\\u2028')
    .replace(/\u2029/g, '\\u2029');
}

module.exports = {
  escapeHtml,
  escapeAttr,
  escapeJs,
};
