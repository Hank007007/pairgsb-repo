'use strict';

/**
 * Turn plain-text links into anchors.
 *
 * The input is character data that the renderer has already escaped, so the
 * anchors produced here are the only markup in the result.
 */
const URL_PATTERN = /(?:[a-z][a-z0-9+.-]*:|\/\/|www\.)[^\s<>"']+/gi;

function linkify(text) {
  return String(text).replace(URL_PATTERN, (matched) => `<a href="${matched}">${matched}</a>`);
}

module.exports = {
  linkify,
  URL_PATTERN,
};
