export function isPlainObject(value) {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function isArrayType(type) {
  return typeof type === "string" && type.endsWith("[]");
}

export function elementType(type) {
  return isArrayType(type) ? type.slice(0, -2) : null;
}

/**
 * Own-property lookup that never reads through an (possibly polluted)
 * prototype chain.
 */
export function hasOwn(object, key) {
  return (
    ((typeof object === "object" && object !== null) ||
      typeof object === "function") &&
    Object.prototype.hasOwnProperty.call(object, key)
  );
}
