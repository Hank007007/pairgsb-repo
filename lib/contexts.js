'use strict';

/**
 * Contexts a placeholder can be bound in. The compiler assigns one of these
 * to every placeholder while it parses a template.
 */
const HTML_TEXT = 'html_text';
const ATTR_DQ = 'attr_dq';
const ATTR_SQ = 'attr_sq';
const ATTR_UNQUOTED = 'attr_unquoted';
const JS_STRING = 'js_string';

module.exports = {
  HTML_TEXT,
  ATTR_DQ,
  ATTR_SQ,
  ATTR_UNQUOTED,
  JS_STRING,
};
