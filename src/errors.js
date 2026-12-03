export const ERROR_CODE = "INVALID_PARAM";

export class BindError extends Error {
  constructor(code, path, detail) {
    super(detail ?? code);
    this.name = "BindError";
    this.code = code;
    this.path = path;
    this.detail = detail;
  }
}

export function invalidParam(path, detail) {
  return new BindError(ERROR_CODE, path, detail);
}

export function isBindError(err) {
  return err instanceof BindError;
}

/**
 * Projects a thrown value into the public response body.
 */
export function toResponse(err) {
  if (isBindError(err)) {
    return { code: err.code, path: err.path, message: err.message };
  }
  return { code: ERROR_CODE, path: "", message: String(err && err.message ? err.message : err) };
}
