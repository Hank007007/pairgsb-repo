'use strict';

const SAFE_HTML = Symbol('ctxbraid.safe-html');

/**
 * A value the library has already composed as trusted HTML. Instances can
 * only be produced through this module, so a value that merely looks like
 * HTML in bound data is never treated as trusted.
 */
class SafeHTML {
  constructor(value) {
    Object.defineProperty(this, SAFE_HTML, {
      value: true,
      enumerable: false,
      writable: false,
      configurable: false,
    });
    this.value = String(value);
    Object.freeze(this);
  }

  toString() {
    return this.value;
  }

  valueOf() {
    return this.value;
  }

  toJSON() {
    return this.value;
  }
}

function safeHtml(value) {
  if (isSafeHTML(value)) return value;
  return new SafeHTML(value);
}

function isSafeHTML(value) {
  return value instanceof SafeHTML && value[SAFE_HTML] === true;
}

module.exports = {
  SafeHTML,
  safeHtml,
  isSafeHTML,
  isSafeHtml: isSafeHTML,
};
