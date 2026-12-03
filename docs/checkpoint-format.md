# Checkpoint format

This document is normative. It describes the on-disk checkpoint format and the
behaviour a conforming reader and writer must exhibit. It says nothing about how
that behaviour is achieved.

## 1. Scope

A checkpoint is a JSON document produced by the workflow engine while it runs
and consumed when the engine resumes. The document contains a variable tree, a
format version, optional metadata, and an optional digest.

## 2. Document shape

```
{
  "formatVersion": 2,
  "meta": { "...": "..." },       // optional, opaque to the reader
  "digest": "…",                  // optional; see §5
  "root": <value tree>
}
```

`root` holds the variable tree. Readers accept the body either as a parsed JSON
value or as the original text; both denote the same document.

## 3. Value trees

A value tree consists of JSON scalars, arrays, and objects, plus *tag nodes*.

### 3.1 Scalars

Strings, numbers, booleans, and `null` are stored verbatim. Numbers retain
their original source text in the stored document; a reader must not assume
that two numerically equal literals were written identically.

### 3.2 Tag nodes

A tag node is an object with a string member `$t` naming a registered tag, and
a payload member `v`:

```
{ "$t": "core.money", "v": { "amount": 1200, "currency": "CNY" } }
```

Additional members beside `$t` and `v` are part of the stored representation
and are carried onto the revived instance.

### 3.3 Own properties only

A reader recognises only own properties of a node. Inherited properties are
not part of the document and carry no meaning.

The member names `__proto__`, `constructor`, and `prototype` are not valid
checkpoint content at any level of the tree — as object members, inside `v`,
inside nested objects or arrays, or as tag payload fields. A document that
contains any of them at any depth is malformed and must be rejected as a whole;
it must not be partially revived, and no instance, prototype, or shared object
may be modified while handling it.

Rejection is required for both the current format version and any older
version a reader is prepared to migrate (§5.4). Validation therefore has to
consider the tree as stored, not only the tree that remains after migration.

## 4. Tags

### 4.1 Tag lifecycle

Tags are registered before a restore begins. Registration associates a tag name
with a constructor; resolution maps a tag name back to that constructor. An
unregistered tag in a checkpoint is an error: restoration fails rather than
substituting a plain object.

### 4.2 Case sensitivity and namespaces

Tag names are case sensitive. `core.money` and `Core.Money` are two distinct
tags and both may be registered independently.

The `core.` prefix is reserved for tags shipped with the engine. A third party
may not register a name beginning with `core.`, regardless of case of the tag
name as written; attempting to do so is rejected at registration time.

Tags shipped with the engine are built in. A later registration must not
replace a built-in tag; the attempt is rejected at registration time. A
built-in tag stays resolvable for the lifetime of the registry.

The case-sensitivity rule applies end to end: a reader resolves a node's tag
exactly as written in the document.

## 5. Integrity

### 5.1 Digest

The digest is a SHA-256 over a *canonical text* of the value tree exactly as it
was stored. Canonical text is produced by deep normalisation of the JSON tree:

- every object at every level has its keys sorted;
- arrays preserve element order;
- scalars are emitted as JSON, numbers by their original source text;
- no whitespace separates tokens.

The digest covers the tree as stored. It is computed before migration and
before revive, and it does not depend on the runtime types a reader later
produces. Two documents that differ only in the insertion order of nested
object keys have the same canonical text and therefore the same digest.

A writer computes the digest over the tree it is about to store; a reader
computes it over the tree it has parsed. Both sides use the same algorithm and
the same canonicalisation rules, so a checkpoint written and then read round
trips to the same digest. This holds for any format version, including after an
older version has been migrated (§5.4).

### 5.2 Comparison

When a document carries a digest, restoration compares the recomputed digest
with the stored one using the canonicalisation of §5.1. A mismatch is a failed
restore. It is not a warning and must not be downgraded to one.

### 5.3 Absence

A document without a digest is accepted; the digest check is simply not
performed.

### 5.4 Migration

Older format versions are upgraded to the current version by a sequence of
migrations, one per version step, applied in ascending order before revive.

Migration operates on the in-memory parsed tree only. It does not rewrite the
stored document, and it does not change the digest: the digest is defined over
the tree as stored (§5.1), so it is computed against the pre-migration tree.

Migration must uphold §3.3. It processes the same untrusted parsed tree that
revive later processes, and a document rejected by §3.3 is rejected whichever
stage first encounters it.

## 6. Built-in tags

The engine ships at least these tags:

| Tag | Runtime type |
|---|---|
| `core.money` | `Money` |
| `core.instant` | `Instant` |
| `core.duration` | `Duration` |
| `core.blob` | `Blob` |

`Instant` is a date-like value; `Duration` carries a millisecond count; `Blob`
carries encoded bytes; `Money` carries an amount and a currency. The precise
runtime representation is not part of this document.
