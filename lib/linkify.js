'use strict';

/**
 * Turn plain-text links into anchors.
 *
 * The input is character data that the renderer has already escaped, so the
 * anchors produced here are the only markup in the result. Every match is
 * checked against the shared link policy and the matched value is escaped
 * for the generated attribute (docs/escaping-model.md section 7).
 */
const { escapeAttr } = require('./escape');
const { isSafeUrl } = require('./url');

const URL_PATTERN = /(?:[a-z][a-z0-9+.-]*:|\/\/|www\.)[^\s<>"']+/gi;

function linkify(text, policy = isSafeUrl) {
  return String(text).replace(URL_PATTERN, (matched) => {
    if (!policy(matched)) return matched;
    return `<a href="${escapeAttr(matched)}">${matched}</a>`;
  });
}

module.exports = {
  linkify,
  URL_PATTERN,
};
