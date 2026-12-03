export const ERROR_CODE = "INVALID_PARAM";

export class BindError extends Error {
  constructor(code, path, detail) {
    super(detail ?? code);
    this.name = "BindError";
    this.code = code;
    this.path = path ?? "";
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
 * Projects a thrown failure into the public response body. The binding
 * contract (docs/api-schema.md §7.2) allows exactly `{ code, path }`; the
 * internal message/detail is never projected, so submitted values can never
 * be echoed in a response (§7.3).
 */
export function toResponse(err) {
  if (isBindError(err)) {
    return { code: err.code, path: err.path || "" };
  }
  return { code: ERROR_CODE, path: "" };
}
