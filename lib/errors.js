'use strict';

/**
 * Error raised while compiling a template. Compilation happens before any
 * data is bound, so template problems surface as soon as the template is
 * saved or first rendered.
 */
class CompileError extends Error {
  constructor(message, position) {
    super(message);
    this.name = 'CompileError';
    this.position = typeof position === 'number' ? position : null;
  }
}

module.exports = { CompileError };
