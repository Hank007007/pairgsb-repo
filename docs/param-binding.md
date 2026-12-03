# Parameter Binding Specification

This document defines how bracketbend turns a raw query string or form body into
the tree that validation and delivery operate on. It is the normative reference
for the parsing stage. It describes required behaviour only and says nothing
about how the parser is organized internally.

A *payload* is a sequence of `name=value` pairs joined by `&`, for example:

```
user[profile][nick]=x&user[roles][]=admin&user[roles][]=editor
```

Values and names are percent-decoded before use. A name without `=` has the empty
string as its value.

## 1. Grammar

```
payload   := pair ( "&" pair )*
pair      := name "=" value
name      := segment ( "[" segment "]" )* ( "[]" )*
segment   := 1*( ALPHA / DIGIT / "_" )
```

Only `[`, `]`, `=`, `&` and `%` are structural. Any other character that appears
inside a segment is literal content of that segment and is subject to §3.1.

## 2. Requests and limits

### 2.1 Request size

The parser receives a payload string that has already been separated from the
transport. Transport-level limits are not its concern.

### 2.2 Structural limits

The following limits apply to every request, independent of route and schema:

| Limit | Value |
|---|---|
| Maximum nesting depth of a name | 4 |
| Maximum number of `name=value` pairs in one request | 256 |
| Maximum number of elements in one array | 64 |

Depth is counted in bracket groups, ignoring a trailing empty group. `a` has depth
0, `a[b]` has depth 1, and `a[b][c][d][e]` has depth 4 and is accepted. A fifth
group is rejected. An empty group at the end of a name adds no depth: `a[]` has
depth 0 and `a[b][]` has depth 1. An empty group that is followed by more groups
is not an append marker and is rejected under §3.2.

Exceeding any limit rejects the whole request during parsing. The parser must not
descend without bound and must not fail with a stack-overflow error on deeply
nested input.

## 3. Keys

### 3.1 Allowed key characters

A bracket segment may contain only `A-Z`, `a-z`, `0-9` and `_`. A pair whose name
contains any other character inside a segment — for example `-`, `.`, a space, or
a stray `[` — rejects the whole request. An empty bracket group is legal only as
the final append marker.

### 3.2 Append marker

A final `[]` appends a value to an array. It may appear only at the end of a name.
`a[][b]=1` is not a legal name.

### 3.3 Conflicting names

If one submitted name implies a scalar at a path and another name implies a
container at the same path (`a=1&a[b]=2`), the request is rejected.

## 4. Structure

### 4.1 Result shape

The parsed result is a plain tree of objects, arrays and strings. Every object in
the tree carries the ordinary object prototype. No name may cause a write to, or
a change of, a prototype anywhere in the tree, directly or indirectly.

### 4.2 Arrays

Arrays arise only from `[]` append markers or from fields that the route schema
declares as arrays. An array element is a value or a subtree rooted at that
element.

### 4.3 Repetition and indices

Whether a repeated name is legal depends on the route schema, not on the parser
alone:

- If the field at that path is declared as an array, repeated submissions are
  collected into that array in payload order.
- If the field is declared as a scalar, submitting it more than once rejects the
  request. Keeping the first or the last value silently is not acceptable.
- If the field is not declared by the route schema, repetition is irrelevant:
  undeclared fields are ignored under §5.4 of `docs/api-schema.md`.

The parser preserves enough information for the validation stage to make this
distinction. Collapsing duplicates before schema lookup loses it.

`a[0]=x` is not an array append and is not a legal object key. Any name that uses
a numeric bracket segment is rejected during parsing. Arrays are built exclusively
with `[]`.

## 5. Failures

Any violation of this document rejects the request before validation runs. The
caller receives an `INVALID_PARAM` error with the shape defined in
`docs/api-schema.md` §7.2. The error identifies the offending path only; it never
includes the submitted value.

## 6. Prototype safety

### 6.1 Global state

A rejected request leaves no trace. Afterwards, newly created plain objects have
exactly the ordinary prototype and no added properties. Requests are independent:
data accepted for one request is never observable by another.

### 6.2 Reserved segments

The segments `__proto__`, `constructor` and `prototype` are forbidden. Their
appearance anywhere in a name — at any depth — rejects the whole request.
