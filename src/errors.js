/**
 * Errors raised while interpreting or executing a JSON Patch.
 */
export class PatchError extends Error {
  constructor(message, { op, path } = {}) {
    super(message);
    this.name = 'PatchError';
    if (op !== undefined) this.op = op;
    if (path !== undefined) this.path = path;
  }
}
