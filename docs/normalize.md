# Canonicalisation contract

This document is the normative description of how a validated document is
canonicalised and what structural limits the intake pipeline enforces. It is
paired with `docs/intake-schema.md`. Both documents are normative; a rule that
appears in one and not the other is still a rule.

---

## 1. What canonicalisation is for

The persisted form must be a function of the payload's meaning and nothing
else. Two payloads that differ only in spelling — key order within a duplicate
group, escaping style, Unicode compatibility forms, negative zero — must
produce the same canonical document and therefore the same persistence
identity. The rules in this document are what makes that true.

Canonicalisation never changes the *type* of an accepted value: an accepted
integer stays an integer, an accepted float stays a float, and an accepted
string stays a string. Where this document says a value is "replaced", the
replacement has the same type as the original unless stated otherwise.

---

## 2. Numbers

Numeric *acceptance* is defined in `docs/intake-schema.md` §2.4. This section
covers what happens to values that were accepted.

* Integers persist exactly. No rounding, no reformatting to exponential form.
* Floats persist as the shortest decimal spelling that round-trips to the
  same binary64 value. `1.0` and `1` are different values for the purposes of
  the canonical document even though they are numerically equal.
* Negative zero is canonicalised to positive zero (§2.4 of the intake
  document). This applies to floats (`-0.0`) as well as to integer-looking
  tokens (`-0`).
* A float that is accepted must be finite in the canonical document. Intake
  rejects non-finite results rather than replacing them; canonicalisation has
  no "repair" step for infinities or NaN.

---

## 3. Strings and keys

### 3.1 Canonical key form

Every object key is rewritten to Unicode NFKC before it is used for *any*
comparison. The persisted key is the NFKC form, not the original spelling.
Raw spellings are not retained anywhere on the intake path.

### 3.2 Scope of the rewrite

The NFKC rewrite applies to object keys. It does **not** apply to string
*values*: values keep their exact code points. This asymmetry is deliberate —
keys are identifiers and must be matched against a whitelist written in
canonical form; values are data.

### 3.3 Escapes

The parser resolves JSON escapes before canonicalisation. `"a"` and
`"a"` are the same key. A key that decodes to the same canonical form as
another key in the same object is a duplicate key, governed by
`docs/intake-schema.md` §5.2.

### 3.4 Empty and whitespace keys

An empty key is legal JSON and is canonicalised to the empty string. A key
made entirely of whitespace is canonicalised by NFKC (which does not strip
it) and is therefore not equal to the empty key. Neither is special-cased.

---

## 4. Canonicalisation order

### 4.1 Order of operations

Canonicalisation is a single pass over the document with the following
*ordered* stages. The order matters; several stages are only correct when the
ones before them have already run.

1. **Decode and range-check the payload.** Structural limits (§6.3) are
   applied here, on the raw token stream, before any value is materialised.
2. **Canonicalise keys to NFKC** and run duplicate-key detection on the
   canonical keys (§3.1, `docs/intake-schema.md` §5.2).
3. **Apply the prototype-key policy** (§9.2) to every object, at every depth.
4. **Coerce and normalise numbers** (§2, `docs/intake-schema.md` §2.4).
5. **Validate against the tenant schema** using canonical paths
   (`docs/intake-schema.md` §3.1).
6. **Assemble the persistence record** and compute its persistence identity
   (`docs/store.md`).

Steps 2 and 3 must both have completed, over the whole document, before step
4 begins. Steps 3 and 5 must have completed before step 6. The identity in
step 6 is computed over the output of step 4, so a value that is going to
change in a later stage must not influence the identity computed earlier.

### 4.2 Idempotence

Applying the pipeline twice to the same payload must produce byte-identical
persistence records and the same persistence identity. In particular, the
number-normalisation stage must be idempotent: given a value it has already
produced, running it again must return an equal value and must not change the
value's type or textual form.

### 4.3 Interaction with duplicate keys in lenient mode

In lenient mode the last occurrence of a duplicate group supplies the value
and the first occurrence supplies the position. Canonicalisation therefore
happens *after* the duplicate group has been collapsed; the surviving value
is canonicalised once, and the discarded values are never canonicalised or
persisted.

---

## 5. Persistence identity

The identity is derived from the canonical document and the tenant identity.
It is stable: the same payload submitted twice under the same tenant yields
the same identity, and two payloads that canonicalise to the same document
yield the same identity. The identity algorithm itself is fixed elsewhere and
is not restated here.

---

## 6. Structural limits

### 6.1 Encoding

Payloads are UTF-8. A payload that is not valid UTF-8 is malformed.

### 6.2 Nesting depth

The maximum nesting depth is **32**. Depth is counted as the number of
container levels entered from the document root: a scalar at the root has
depth 0, an object or array at the root has depth 1, a member of that
container has depth 2, and so on. Both objects and arrays count, and mixed
nesting counts as the sum of the levels. A document that would require
entering a 33rd container is rejected as a limit failure. The limit applies to
the input document, not to any intermediate representation.

### 6.3 Size limits

* A single array may contain at most **100000** elements. This is per array,
  not per document.
* A payload may be at most **8 MiB** (8 * 1024 * 1024 bytes) in total.
* Individual string values may be at most **1 MiB** of UTF-8. This is a
  guard against decompression-style amplification, not a semantic rule; a
  string over the limit is a limit failure, not a schema failure.
* The number of distinct keys in a single object may be at most **10000**.

Limits are checked during parsing (§4.1 step 1), not after a value has been
fully built. A payload that exceeds any of them fails with `limit_exceeded`
and no partial document is produced. Exceeding a limit is a parse-level
failure: it is distinguishable from a schema rejection, and it is reported
even in lenient mode.

### 6.4 Why the limits are parse-level

The limits exist because the parser is recursive and the values are
materialised into memory. A document that violates them may be rejected by a
naive implementation only after exhausting the call stack or the heap. The
contract is that rejection happens before that point, which means the checks
belong in the token stream, not in a post-hoc walk of the parsed tree.

---

## 7. Key canonicalisation details

NFKC is applied per key component. Dots in a key are *not* path separators:
a key literally named `a.b` is a single segment and must not be confused with
the path `a` → `b`. The path notation used in errors and in the whitelist
distinguishes the two, and the canonical document never rewrites a dotted key
into a nested object.

---

## 8. Arrays

Array order is preserved. Elements are canonicalised by the same rules as
object members. The depth and size limits apply to arrays per §6. The parser
must not build an array incrementally past its limit; the check is on the
element count as tokens arrive.

---

## 9. Reserved keys

### 9.1 The reserved set

The reserved key set is:

```
__proto__
constructor
prototype
```

Comparison is on the **canonical** key form (§3.1). A reserved key introduced
through an escape sequence or a compatibility spelling is still reserved —
`"__proto__"` is the same key as `__proto__`.

### 9.2 Prototype-key policy

The policy is **reject**, not strip. An object that contains a reserved key
is a prototype-key failure. This applies:

* at every depth, including inside arrays and inside nested objects;
* in **both** strict and lenient mode;
* before the tenant schema is consulted, so a schema that happens to list the
  key does not make it acceptable;
* before the persistence record is assembled, so a reserved key can never
  reach a downstream consumer.

Stripping a reserved key is *not* an acceptable implementation of this
policy: silently removing it both hides the upstream defect and changes the
document's meaning. The failure must be visible to the caller.

### 9.3 Why parse-time

Reserved keys are a security boundary between the intake service and the
downstream Node service, which builds objects from the persisted document. A
reserved key that reaches that service is a prototype-pollution vector. The
policy therefore belongs on the intake path, and a component that consumes
canonical documents may assume the reserved set never appears.

---

## 10. Failure atomicity

If any stage fails, no persistence record is produced and no identity is
computed. A payload is persisted all-or-nothing. A retry of a failed payload
must fail the same way; intake is deterministic.
