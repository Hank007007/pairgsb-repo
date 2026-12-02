# Intake schema contract

This document is the normative description of how an inbound JSON payload is
interpreted on the way into jsonsieve. It is paired with `docs/normalize.md`,
which covers canonicalisation and structural limits. Where the two documents
overlap, both clauses apply; neither document is a summary of the other.

Nothing in this document describes an implementation. It describes the
observable behaviour that an intake pipeline must have.

---

## 1. Scope and vocabulary

* **payload** — the raw bytes handed to the intake endpoint by an upstream
  system. Payloads are UTF-8.
* **document** — the JSON value encoded by a payload.
* **tenant schema** — the per-tenant declaration of which keys are accepted.
  Its file format is fixed and is not part of this document.
* **canonical key** — the form a key takes after the string canonicalisation
  described in `docs/normalize.md` §3. Every rule below that talks about
  "the same key" means the same *canonical* key.
* **strict mode** — intake with a tenant schema attached.
* **lenient mode** — intake with no schema. Used by the reconciliation
  importer, which only needs the values.

---

## 2. Value model

### 2.1 Null, booleans, strings

`null`, `true` and `false` are accepted as-is. Strings must be valid UTF-8 and
must survive a round trip through the canonicalisation rules without loss of
information that the tenant schema relies on. A string that contains a lone
surrogate escape is rejected as malformed input.

### 2.2 Integers

A number token with no fraction and no exponent is an **integer**. Its value
is the exact mathematical integer written in the payload. Integers are never
converted to floating point at any stage of intake.

### 2.3 Floats

A number token that contains a fraction, an exponent, or both is a **float**.
Its value is the nearest IEEE-754 binary64 value to the decimal literal, using
round-half-to-even. Floats are never widened to arbitrary precision and are
never re-serialised from their original token text.

### 2.4 Numeric acceptance

1. An integer token is accepted only if its mathematical value lies in the
   inclusive range `-9007199254740991 .. 9007199254740991` (that is,
   `-(2**53 - 1) .. (2**53 - 1)`). An integer outside that range is rejected;
   it is never truncated, wrapped, clamped, or silently re-typed as a float.
   This applies at every depth, inside arrays as well as objects, and applies
   equally in strict and lenient mode.
2. A float token is accepted only if the nearest binary64 value is finite.
   A literal whose magnitude is too large to be represented (`1e400` and
   similar) is rejected rather than accepted as an infinity or as `null`.
   A literal whose magnitude is too small to be represented (`1e-400` and
   similar) is accepted and has the value zero.
3. Negative zero has exactly one representation in the canonical document:
   positive zero. `-0`, `-0.0` and `-0e5` all canonicalise to `0`, regardless
   of whether the token was lexed as an integer or a float.
4. A float whose fractional part is zero is *not* re-typed as an integer.
   `2.0` and `2` are distinct tokens and may be distinct under the tenant
   schema, although they compare equal numerically.
5. Rejection under this section is reported as a numeric range failure with
   the path of the offending value, and no part of the document is persisted.

---

## 3. Tenant schema

### 3.1 Key whitelist

The whitelist is a **path whitelist**, not a flat set of names.

* A whitelist entry such as `user.role` names one path: the key `role` inside
  the object stored under the key `user` at the document root. It does not
  authorise `role` anywhere else in the document.
* When validation descends into a nested object, the whitelist that applies
  to that object is the subtree of the whitelist rooted at the path that led
  to it. The root whitelist does not carry over into a nested object.
* A key whose canonical form is not the next segment of any whitelisted path
  for the object it appears in is rejected. Rejection is all-or-nothing: a
  payload with one unlisted key is rejected in full, not filtered down to the
  listed keys.
* A whitelist entry may terminate at an object (`user` on its own) to mean
  "any value is accepted here, but only under the keys enumerated by the
  deeper entries that share this prefix". An object with no deeper entries
  and no wildcard accepts no keys.
* Duplicate detection uses canonical keys; see §5.2.

### 3.2 Wildcard segments

A whitelist segment may be the single character `*`, meaning "exactly one key
at this level, whatever its canonical name". A wildcard does not cross more
than one level and does not make the wildcarded key itself reserved: a key
that `docs/normalize.md` §9.2 forbids stays forbidden even if a wildcard
would otherwise match it.

### 3.3 Required and optional keys

The schema file marks keys as required or optional. A missing required key is
a schema failure. An optional key that is absent is simply absent; it is never
materialised as `null`. Extra keys are governed by §3.1 and never by a
"pass through unknown keys" fallback.

---

## 4. Validation outcome

Validation produces one of three outcomes:

1. **accepted** — the document matches the schema and proceeds to
   canonicalisation and persistence;
2. **rejected** — the document does not match, and the caller receives a
   schema failure naming the first offending path in document order;
3. **malformed** — the payload could not be parsed at all, or violated a
   structural limit from `docs/normalize.md` §6.3.

A rejected document is not partially persisted. A malformed document never
reaches schema validation.

---

## 5. Objects

### 5.1 Key order

Object key order is preserved from the payload through to canonicalisation.
Key order is observable: it is part of the canonical serialisation used for
persistence, and downstream systems rely on it for deterministic diffs.

### 5.2 Duplicate keys

Duplicate keys are detected on **canonical** keys, after the string
canonicalisation of `docs/normalize.md` §3. Two keys that differ only by a
canonicalisation-equivalent spelling (for example a full-width `ａ` versus an
ASCII `a`) are duplicates. Note that a raw-text comparison is not sufficient
to detect this: the check must happen after canonicalisation.

The policy depends on the mode:

* **strict mode** — if any object anywhere in the document, at any depth,
  contains the same canonical key more than once, the entire payload is
  rejected with a duplicate-key failure. Last-one-wins is *not* permitted in
  strict mode, even if the duplicate values are equal, and even if one of the
  copies is later found to be outside the whitelist.
* **lenient mode** — the last occurrence in document order wins. The value
  from the last occurrence is kept; the position of the key in the canonical
  output is the position of its **first** occurrence, so that reordering
  duplicates cannot change the persisted ordering.

The duplicate check is a property of the document, not of the schema: a
duplicate key that the schema would reject anyway is still reported as a
duplicate first, because the document-order scan happens before schema
validation (`docs/normalize.md` §4.1).

### 5.3 Empty objects

An empty object is a valid JSON value. Under a schema that lists no keys for
that position it validates; under a schema that requires at least one key it
does not. Empty objects are never dropped.

---

## 6. Arrays

Arrays preserve element order. An array is not an object: the whitelist does
not apply to array elements, and duplicate detection does not apply to array
elements. Structural limits on arrays are given in `docs/normalize.md` §6.3.
Heterogeneous arrays are permitted unless the tenant schema says otherwise.

---

## 7. Error reporting

Every rejection carries:

* a stable machine-readable code (`parse_error`, `limit_exceeded`,
  `number_out_of_range`, `duplicate_key`, `prototype_key`, `schema_error`);
* a path expressed in RFC 6901 JSON Pointer syntax, with the empty string
  meaning the document root;
* a human-readable message that does not embed any part of the payload other
  than the offending path.

Codes are part of the contract. Callers branch on the code, never on the
message. A duplicate-key failure and a schema failure are different codes even
when they concern the same key.
