# Query filters

A filter is a JSON document supplied by a business service. It is built from
end-user input, so the gateway treats every byte of it as untrusted. This
document defines the wire format and the rules the gateway must enforce.

## 1. Wire format

A filter is a single JSON value. Object key order is part of the wire format:
the gateway preserves it while parsing and never re-emits a filter with keys
reordered except when producing its internal canonical form (§4).

Repeating a key inside one object is not part of the supported wire format.
The canonical form retains the first occurrence of a repeated key.

The entire input must be consumed by the root value. Bytes after the root
value — including whitespace-trimmed fragments, a second document, or a
trailing comment — make the filter invalid. Inputs such as

```
{"a": 1}{"$where": "sleep(1)"}
```

are rejected in full; the second document is never a candidate for evaluation.

## 2. Limits

### 2.1 Depth and size

Two limits apply to every filter:

| limit | value |
|---|---|
| maximum nesting depth | 24 |
| maximum total object keys | 512 |

- **Depth** is the number of nested containers, counting the root as depth 1.
  A scalar at depth 24 is accepted; a container at depth 25 is not. The limit
  applies uniformly to objects and arrays. Exceeding it is a parse error and
  must be detected while parsing, before any recursive walk of the resulting
  tree.
- **Total object keys** is the sum of the number of members of every object in
  the document, at any depth, including objects nested in `$or` arrays.
  Exceeding it is a parse error.

The limits exist so that a hostile document cannot exhaust the gateway's stack
or memory before the document has been validated. A filter that violates
either limit is rejected with the same class of error as malformed JSON.

### 2.2 Value types

Only JSON `null`, booleans, numbers, strings, objects, and arrays are accepted.
Numbers must be syntactically valid JSON numbers and are preserved as written
on the wire.

## 3. Operators

### 3.1 Field names

A field name is a JSON object key that does not begin with `$`. Field names
select paths in a document.

A key that begins with `$` is valid only when it names an operator defined in
§3.2 — including the operators that §3.2 permanently forbids. Any other
`$`-prefixed key, such as `$schema`, is an unknown operator and makes the
filter invalid at parse time. The filter language has no escape syntax for
literal `$` field names; callers that need to query such a field must not send
it through this gateway.

Object keys are additionally invalid when they contain a NUL byte (`U+0000`).
The transport layer truncates at NUL and the audit sink must never receive a
key a downstream collector could split; rejecting the key at parse time keeps
both consistent.

### 3.2 Operator allowlist

The permitted operators are:

| operator | argument |
|---|---|
| `$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte` | any value |
| `$in`, `$nin` | array of values |
| `$exists` | boolean |
| `$and`, `$or`, `$nor` | non-empty array of filters |
| `$not` | filter |
| `$regex` | string |

The following operators are **never** permitted, at any depth, in any
position, and regardless of tenant configuration:

- `$where`
- `$function`
- `$accumulator`

These operators execute server-side code. There is no tenant for which the
gateway enables them, and there is no configuration switch that relaxes this
rule. The rejection is identical whether the operator appears at the root,
nested under a field, or inside an array element of `$and` / `$or` / `$nor`:

```
{"$or": [{"age": {"$gt": 3}}, {"$where": "sleep(1000)"}]}
```

must be rejected with the same error as `{"$where": "sleep(1000)"}`.

The `Policy.Strict` switch selects additional, tenant-specific restrictions on
the remaining operators. It never governs the three operators above.

Validation must cover exactly the tree that will be compiled and sent to the
driver. A validation pass that inspects a different representation of the
filter than the one handed to the driver does not satisfy this section.

## 4. Values and canonical form

### 4.1 Canonical form

The gateway derives a canonical form of every filter for caching and auditing.
Canonicalization:

- orders object members deterministically;
- preserves all values, including strings and numbers, byte for byte;
- **preserves every operator and field name**, including operators that the
  allowlist will reject. Canonicalization is not a validation step and must
  never be used as a filter's safety gate.

### 4.2 Nested equality

A field predicate written with an explicit `$eq` is semantically identical to
the shorthand form:

```
{"status": "active"}
{"status": {"$eq": "active"}}
```

Both forms must produce the same canonical form, at any depth and inside array
elements of logical operators. Two filters that differ only in such rewrites
must share a cache entry.

### 4.3 Numbers

Numeric literals are preserved exactly as written. `1`, `1.0`, and `1e0` are
distinct on the wire and remain distinct in the canonical form.

### 4.4 Nulls and booleans

`null`, `true`, and `false` are literals. They are never field references.

### 4.5 `$`-prefixed string values

A string value that begins with `$` may denote a field reference rather than a
literal, depending on the tenant policy. The rule is positional:

- A string value in the value position of `$eq`, `$ne`, `$gt`, `$gte`, `$lt`,
  `$lte`, `$in`, `$nin`, `$regex`, or as the right-hand side of a field
  predicate is a candidate field reference when it begins with `$` and the
  remainder is a non-empty field path.
- A string value in an object key position is never a field reference; keys are
  governed by §3.1.
- A string value inside an array being matched against a field (for example an
  `$in` list) is a literal, not a field reference.

Field references are disabled for every tenant policy shipped with the
gateway. When they are disabled, `$`-prefixed string values in value positions
are literal strings. The escape `$$` — a literal string beginning with a single
`$` — is reserved for policies that enable field references.

## 5. Error reporting

Every rejection is reported to the caller as an error. Parse errors and policy
errors are distinct; a rejection for `$where` must name the operator and the
path at which it was found, and must not depend on whether any other part of
the filter was valid.
