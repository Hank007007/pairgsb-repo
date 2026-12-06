'use strict';

/**
 * Link policy shared by the rendering entry points.
 *
 * There is one policy and every entry point consults it
 * (docs/escaping-model.md section 4.1).
 *
 * A target is usable only when its scheme is exactly http, https, mailto or
 * tel, or when it is a relative path that begins with exactly one "/".
 * Control characters, leading whitespace, protocol-relative paths and
 * allowed scheme prefixes that hide another scheme after the colon (for
 * example "http:javascript:alert(1)") are all rejected.
 */
const ALLOWED_SCHEMES = new Set(['http', 'https', 'mailto', 'tel']);
const SCHEME_PREFIX = /^([A-Za-z][A-Za-z0-9+.-]*):/;
const CONTROL_CHARACTER = /[\x00-\x1F\x7F]/;

function isSafeUrl(href) {
  const value = String(href == null ? '' : href);
  if (value === '') return false;
  if (CONTROL_CHARACTER.test(value)) return false;
  if (/^\s/.test(value)) return false;

  const schemeMatch = SCHEME_PREFIX.exec(value);
  if (schemeMatch) {
    const scheme = schemeMatch[1].toLowerCase();
    if (!ALLOWED_SCHEMES.has(scheme)) return false;
    // An http(s) navigation target uses the standard "//authority" form;
    // a bare "http:..." prefix must not smuggle another scheme.
    if ((scheme === 'http' || scheme === 'https') && !/^https?:\/\//i.test(value)) {
      return false;
    }
    return true;
  }

  return /^\/(?!\/)/.test(value);
}

module.exports = {
  isSafeUrl,
};
