'use strict';

/**
 * Link policy shared by the rendering entry points.
 *
 * A target is usable when it is an http or https URL, a mailto: or tel:
 * address, or a relative path that begins with a single "/".
 */
function isSafeUrl(href) {
  const value = String(href == null ? '' : href).trim();
  if (value === '') return false;
  if (value.startsWith('http')) return true;
  if (/^mailto:/i.test(value)) return true;
  if (/^tel:/i.test(value)) return true;
  if (/^\/(?!\/)/.test(value)) return true;
  return false;
}

module.exports = {
  isSafeUrl,
};
