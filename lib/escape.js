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
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

/**
 * Escape a value for use inside a JavaScript string literal in a <script>
 * element.
 */
function escapeJs(value) {
  return String(value).replace(/['"\\]/g, (ch) => {
    if (ch === "'") return "\\'";
    if (ch === '"') return '\\"';
    return '\\\\';
  });
}

module.exports = {
  escapeHtml,
  escapeAttr,
  escapeJs,
};
