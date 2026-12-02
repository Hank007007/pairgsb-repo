# Persistence contract

This document covers the final stage of intake: turning a canonical document
into a durable record. It is normative. It is paired with `docs/intake-schema.md`
and `docs/normalize.md`.

---

## 1. Record shape

A persistence record is the canonical document plus provenance:

* the tenant identity that submitted it;
* the canonical serialisation of the document;
* the persistence identity (also called the idempotency key);
* the receive sequence number.

The record is immutable once written.

---

## 2. Canonical serialisation

Serialisation is compact UTF-8 JSON with no insignificant whitespace. Object
keys keep canonical document order (`docs/intake-schema.md` §5.1). Floats use
the shortest round-tripping decimal form (`docs/normalize.md` §2). Strings are
emitted with the minimum escaping required by RFC 8259.

---

## 3. Persistence identity

The identity is a hash over:

1. the tenant identity;
2. the canonical serialisation of the document.

It is not computed over the raw payload, over the pre-canonical token stream,
or over any intermediate value that a later canonicalisation stage might
change. This is what makes replays idempotent: the same payload delivered
twice produces the same identity and is stored once.

The hash algorithm and encoding are fixed elsewhere in the service and are
not restated in this document. Callers must not assume anything about the
hash beyond its stability.

### 3.1 Replay

A record whose identity already exists is not written again. The existing
record is returned. A replay whose canonical document differs from the stored
one cannot have the same identity, and so cannot collide by construction.

---

## 4. What the store may assume

The store consumes canonical documents. It may assume, because the intake
pipeline guarantees it:

* every key is in NFKC form;
* no reserved key from `docs/normalize.md` §9.2 appears anywhere;
* every number is within the acceptance range;
* every object and array is within the structural limits;
* the document has passed tenant schema validation.

The store does not re-run canonicalisation. In particular, it does not
re-coerce numbers: re-coercion would mean identity is computed over one form
of a value and the record stores another.

---

## 5. Failure atomicity

A record is written whole or not at all. If identity computation or
serialisation fails, no record exists and no sequence number is consumed.
