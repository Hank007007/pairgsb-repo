# Schema resolution on the bus decode path

This document specifies how a consumer turns a binary payload into a value
shaped by the reader schema it has registered locally.  The producer chose
the reader schema without knowing it: it declared a *writer* schema when it
connected and encoded its records with that schema alone.  The decode layer
is responsible for every difference between the two.

The key words MUST, MUST NOT, SHOULD, and MAY are used as in RFC 2119.

Terminology used throughout:

- **writer schema** — the schema the producer announced for its stream.
- **reader schema** — the schema the consumer registers for the topic.
- **named type** — `record`, `enum`, or `fixed`.
- **anonymous type** — a primitive, `array`, `map`, or `union`.

---

## 1. Decoding pipeline

1. The consumer reads a payload that begins at the first byte of a record.
   There is no framing inside the payload: the reader schema tells the
   decoder exactly how many bytes each field occupies.
2. Resolution is computed once per (writer schema, reader schema) pair and
   reused for every record of the stream.
3. Every value is read according to the *writer* schema.  The reader schema
   decides what the value becomes, never how many bytes it takes.
4. A payload that cannot be decoded under the writer schema — truncated,
   structurally impossible, or violating a constraint stated below — MUST be
   rejected with an explicit error.  Producing a partially filled record is
   not acceptable.

The remainder of this document describes the rules resolution applies.

---

## 2. Names and identity

### 2.1 Fullnames

Every named type has a `name` and optionally a `namespace`.  Its **fullname**
is the identity used for comparison; the short name alone has no meaning
outside its namespace.

### 2.2 Default namespace inheritance

A named type declared inside a record inherits that record's namespace when
it declares none of its own.  An explicit `namespace` on the declaration
overrides the inherited one.

### 2.3 A dotted `name` is a fullname

If `name` contains at least one dot, the value of `name` is the fullname in
its entirety.  Any `namespace` present on the same declaration, inherited or
explicit, MUST be ignored.  For example a record declared with

```json
{"type": "record", "name": "com.acme.User"}
```

is `com.acme.User`, even when it is nested inside a record in namespace
`billing`.  It is NOT `billing.com.acme.User`, and it is NOT `User`.

Consequences:

- Two named types are the same type only when their fullnames are equal.
- `a.User` and `b.User` are distinct types.  A reader for `b.User` MUST NOT
  accept a record written as `a.User`.
- Short names may repeat freely across namespaces; a lookup that considers
  only the short name is not a lookup under this specification.

### 2.4 References

A reference to a named type resolves against fullnames: a dotted token is
looked up as a fullname directly; an undotted token is first qualified with
the enclosing namespace and only then, as a fallback, looked up as a
top-level name.

---

## 3. Resolution rules

Resolution compares the writer schema to the reader schema top-down.

### 3.1 Primitives and promotion

Two primitives resolve when they are the same kind, or when the writer kind
may be promoted to the reader kind:

| writer | may be read as |
|---|---|
| `int` | `long`, `float`, `double` |
| `long` | `float`, `double` |
| `float` | `double` |
| `string` | `bytes` |
| `bytes` | `string` |

No other primitive conversion is permitted.  The reader MUST NOT widen
`double` back to an integer kind, and MUST NOT silently reinterpret an
unrelated pair.

### 3.2 Unions

A union is decoded from a **branch index** written before the branch value.
The index is a zig-zag variable-length integer; see §5.1 for its bounds.

Reader-side selection depends on which side is a union:

- **Writer union, reader union.**  For each writer branch, the reader picks
  the branch the writer actually wrote, matching by the *type identity* of
  the branch.  Matching MUST consider fullnames for named types and MUST
  consider the branch's own kind — a candidate that merely shares a short
  name with the writer branch is not a match.  When several reader branches
  are type-compatible, the first one in reader order wins.  Branches that
  find no reader counterpart make the whole resolution fail when a record
  actually selects them; a resolution that is never exercised for such a
  branch may be built, but decoding an index that lands on it MUST raise.
- **Writer union, non-union reader.**  Each writer branch is matched against
  the single reader schema.  An index selecting a branch that does not
  resolve against the reader MUST raise.
- **Non-union writer, reader union.**  The writer schema is matched against
  the reader branches in order and the first compatible branch is used.  If
  none is compatible the pair does not resolve at all.

The index written by the producer is the index into the **writer** union.
A reader MUST NOT renumber it: it identifies bytes on the wire, not a
position in the reader's branch list.

An index that is negative or at least as large as the number of writer
branches does not describe any value.  Decoding MUST raise an explicit
error; it MUST NOT index a list out of range, wrap around, or return any
value.

### 3.3 Records

Fields are aligned by name and by field alias:

- A writer field matches a reader field when their names are equal, or when
  the writer field's name appears in the reader field's `aliases`.
- A writer field with no reader counterpart is decoded and discarded.
- A reader field with no writer counterpart is filled from its declared
  default (§4); if it has none, resolution fails.
- The resolved schema of a matched pair is applied to the value.

Field order is irrelevant on both sides; only names, aliases and the writer's
declared field order determine the bytes consumed.

### 3.4 Enums

A writer enum resolves to a reader enum only when their fullnames match (or
an alias applies, §3.6).  A symbol present in the reader is produced
unchanged.  A symbol absent from the reader becomes the reader enum's
`default` when one is declared; otherwise resolution fails.

### 3.5 Arrays, maps, fixed

- Arrays resolve when their item schemas resolve; maps likewise for values.
- Fixed types resolve when their fullnames match and their sizes are equal.
  A size mismatch is an error, not a truncation.

### 3.6 Aliases

A reader named type or reader field MAY declare `aliases`.  An alias makes
the reader accept a writer type or field whose name equals the alias.

- Aliases are declared on the reader side only.  Writer-side aliases have no
  effect on resolution.
- An alias resolves **exactly one level**: it maps a writer fullname to a
  reader declaration.  Aliases are not followed transitively — if reader
  type `R` lists alias `A`, and a second reader type lists alias `R`, a
  writer named `A` does not reach the second type.
- For named types the comparison is between **fullnames**.  An alias that
  contains no dot is qualified with the declaring type's namespace before
  comparison.  An alias is never matched against a writer's short name alone.

---

## 4. Default values

### 4.1 When defaults apply

A reader field's `default` supplies a value only when the writer produced no
value for that field at all — the field is absent from the writer schema.

A default MUST NOT stand in for a value the writer *did* produce.  If the
writer wrote a value and resolution of that value against the reader field
fails, the record is undecodable.  Substituting the default would silently
replace real data with placeholder data and is forbidden.

### 4.2 Defaults and unions

A default for a field whose reader schema is a union has two extra
requirements:

1. The default value MUST conform to the **first** branch of the union.
   Union defaults are not tagged with an index; the first branch is the only
   interpretation available.
2. The first branch MUST be compatible with the writer's type for that field
   when the writer produced a value.  A schema whose union default sits on a
   later branch is invalid and MUST be rejected when the schema is registered
   or when resolution is compiled — not silently repaired by moving the
   default or picking the branch it happens to fit.

A record whose writer value selects a branch the reader union does not
accept MUST raise.  Falling back to the field default in that situation is
the same forbidden substitution as §4.1.

### 4.3 Default encoding

Defaults are expressed in the schema's JSON form, not in the binary form:
a `bytes` default is a JSON string whose code points give the bytes, a
`fixed` default likewise with the declared length, an `enum` default is a
symbol name, and so on.  An array or map default is the corresponding JSON
array or object.  A default that does not conform to its declared schema is
invalid.

---

## 5. Binary encoding constraints

### 5.1 Variable-length integers

`int` and `long` are zig-zag encoded: the low bit of the decoded unsigned
value is the sign, and the remaining bits are the magnitude.

- A `long` occupies at most 10 bytes; its payload MUST fit in 64 bits.
  A byte sequence that continues past the tenth byte, or whose tenth byte
  carries bits beyond the 64-bit range, does not encode a `long`.
  Decoding MUST raise a clear error.  It MUST NOT return a wrapped,
  negative, or arbitrarily large value and continue.
- An `int` MUST additionally fit in 32 bits.  Out-of-range values MUST raise.
- A truncated encoding (end of stream before the continuation bit clears)
  MUST raise.

### 5.2 Length prefixes

`bytes` and `string` values are prefixed by their length as a `long`.  A
negative length, or a body shorter than the declared length, MUST raise.

### 5.3 Union and enum indices

See §3.2 for union indices.  An enum index MUST be within the writer enum's
symbol range; anything else raises.

### 5.4 Decimal

A `decimal` logical type annotates `bytes` or `fixed`.

- The payload is a **big-endian two's complement** integer, i.e. a signed
  number.  The most significant bit of the first byte is the sign bit.
  Reading it as an unsigned integer is wrong for every negative value.
- The logical value is `unscaled × 10^(-scale)`.  A payload of unscaled
  `-12345` with `scale` 2 is `-123.45`.  The scale MUST be applied; it is
  not decoration.
- The number of decimal digits in the unscaled value MUST NOT exceed
  `precision`.  A value that violates precision is an error.
- For `fixed`, the payload occupies exactly `size` bytes; leading bytes are
  sign extension.

The same rules apply whether the decimal arrives as a top-level value, a
union branch, or a record field.

---

## 6. Recursion and depth

### 6.1 Depth limit

A schema may be recursive: a record refers to itself, directly or through
an array or map.  Because Avro does not delimit a record with a length, a
malicious or corrupt payload can nest arbitrarily deep and exhaust the
stack.

- Decoding MUST enforce a maximum nesting depth.  Every record, union,
  array and map level counts as one step.
- Exceeding the limit MUST raise an explicit error naming the limit.
- The limit MUST be enforced on the path used for real records — the one
  reached through the registry and resolution layer — not only on a
  direct, unwrapped decode entry point.  A decode path that constructs its
  own unbounded decoder is non-conforming.
- Parsing a recursive schema document also has a depth bound, so that a
  hostile schema cannot exhaust the stack before any payload arrives.

The default limit is 64 levels and is configurable on the registry.

---

## 7. Parser cache

Resolvers are cached per (writer schema, reader schema) pair.  The cache key
MUST identify the writer schema by its **fullname** and by a fingerprint of
the schema's **content**.

Two producers may announce records with the same short name and different
namespaces, or the same fullname with different fields.  Neither may be
served the other's resolver:

- A key built from the short name alone collides across namespaces.
- A key that omits a content fingerprint collides across schema revisions
  of the same name.

A cache hit is valid only when both the fullname and the fingerprint match.
Registering a new schema under an existing key MUST replace or bypass the
cached entry rather than silently reusing it.

---

## 8. Error reporting

All failures described here surface as exceptions distinguishable from
successful decoding:

- malformed bytes, out-of-range indices, out-of-range integers, precision
  violations — decoding errors;
- an incompatible writer/reader pair, including an unaccepted union branch
  or an invalid union default — resolution errors;
- a schema document that does not parse, including an invalid default or an
  alias that cannot be interpreted — schema errors.

Consumers rely on the distinction: a decoding error means the producer sent
corrupt data, a resolution error means the registered reader schema does not
describe this stream.  Neither may be reported as a successful decode.
