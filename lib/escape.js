'use strict';

/**
 * Escaping primitives for the contexts the compiler distinguishes.
 *
 * Each function returns a plain string. Whether a value may bypass escaping
 * is decided by the renderer before it calls one of these; none of them
 * inspect SafeHTML.
 */

const HTML_TEXT_MAP = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};

/**
 * Escape a value for use where character data is allowed.
 */
function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, (ch) => HTML_TEXT_MAP[ch]);
}

/**
 * Escape a value for use inside an attribute value.
 */
function escapeAttr(value) {
  return String(value).replace(/[&<>"']/g, (ch) => HTML_TEXT_MAP[ch]);
}

/**
 * Escape a value for use inside a JavaScript string literal in a <script>
 * element. The backslash is escaped first so the escapes inserted below are
 * not themselves re-escaped.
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
