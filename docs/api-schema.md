# Schema, Validation and Delivery Specification

This document defines the route schema format, how submitted data is validated
against it, and what handlers receive. It is the normative reference for
everything after parsing.

## 5. Route schemas and delivery

### 5.1 Declared fields

Each route declares the fields it accepts as a table of dotted paths. A
declaration names a path and a type:

```
user.profile.nick    string
user.roles           string[]
user.age             number
```

A path may name a leaf or a container. A container is declared implicitly by the
existence of dotted descendants, and explicitly when its own type is `object` or
an array of objects.

### 5.2 Types

| Type | Meaning |
|---|---|
| `string` | A single string value |
| `number` | A numeric value |
| `boolean` | A boolean value |
| `string[]`, `number[]` | An array whose elements have the stated type |
| `object` | A container |
| `object[]` | An array of containers with the declared child paths |

Absent values are not coerced into a type. A present value of a declared scalar
type is normalized to that type before delivery: a numeric string becomes a
number, and the strings `"true"` and `"false"` become booleans. A value that
cannot be normalized fails validation.

### 5.3 Defaults

A declaration may carry a default. A default applies only when the request does
not supply the field at all; an explicitly submitted empty value counts as
supplied. Defaults are part of the route definition and are never modified at
runtime.

Defaults are materialized per request. A handler that mutates the object it
receives — including nested default values and default arrays — must not affect
any later request. No two requests share mutable state.

### 5.4 Undeclared fields

Fields absent from the route schema are ignored silently. They must not produce an
error, and they must not reach the handler: not at the top level, not inside
nested containers, and not inside array elements. Ignoring is not rejecting; a
request carrying undeclared fields still succeeds. The delivered object contains
declared fields only, with defaults applied and undeclared data removed at every
depth.

### 5.5 Handler input

The handler receives one argument, `ctx`, with the bound parameters under
`ctx.params`. The handler signature does not change.

## 6. Validation

### 6.1 Same data as delivery

Validation runs over exactly the data that delivery uses. The object validation
inspects and the object the handler receives are the same data: nothing removed
during validation may reappear in delivery, and nothing rejected during validation
may reach delivery.

### 6.2 Field checks

For each declared field:

- Missing and no default: the field is absent from the delivered object.
- Missing with a default: the default is delivered.
- Present: the value must match the declared type, otherwise the request is
  rejected.

### 6.3 Arrays

Every element of a declared array is validated against the element type. This is
recursive: an array of objects validates the declared fields of each element, and
an array of arrays validates one level deeper. Validation does not stop at the
array node, and undeclared fields inside elements are removed in delivery.

### 6.4 Traversal

Only fields actually present in the request are candidates for validation. Data
inherited through a prototype chain is never treated as submitted data.

## 7. Errors

### 7.1 Internal failures

Failures are represented by an error carrying the `INVALID_PARAM` code and the
path at which the failure occurred.

### 7.2 Response shape

All binding and validation failures produce the same response:

```
{ code: "INVALID_PARAM", path: "<dot-separated path>" }
```

`path` identifies where the failure occurred and is built from schema names. The
response contains exactly these fields.

### 7.3 No value echo

Error responses do not contain any user-submitted value. In particular, an error
message, if one exists internally, is not interpolated into the response. A
password submitted in the wrong shape never appears in the response.

### 7.4 Status

The error carries the `INVALID_PARAM` code. Transport-level status mapping is the
caller's concern and is not part of this document.
