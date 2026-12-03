# hydratag-revive — design notes

`hydratag-revive` converts between the JSON checkpoints a workflow engine
writes while it runs and the live value trees it uses when it resumes.

This document describes the architecture and the invariants the system is
built around. The normative source is `docs/checkpoint-format.md` and
`docs/restore-policy.md`; where this document and those disagree, those win.

## 1. Pipeline

A checkpoint travels through the following stages, in order:

```
stored JSON text
  → parse                       (restoreCheckpoint)
  → quota enforcement           (store/quota.js)
  → structural validation       (codec/revive.js)
  → digest recomputation        (codec/digest.js)
  → version migration           (migrate.js)
  → revive tags                 (codec/revive.js)
  → live value tree
```

The writer is the inverse up to revive: it serialises a live tree into tagged
JSON and records a digest of that JSON. Writer and reader share one digest
implementation, which is what makes the reader's recomputation agree with the
writer's stored value.

Quota enforcement, structural validation and digest recomputation all operate
on the *stored* tree — the parsed JSON, before any runtime object exists and
before migration mutates anything. Revive is the last stage.

## 2. Value model

A checkpoint's `root` is a tree of JSON scalars, arrays, plain objects and tag
nodes. A tag node is `{ "$t": "<tag>", "v": <payload> }`. Revive replaces each
tag node with an instance of the class registered for its tag; other nodes are
rebuilt as ordinary arrays and objects.

A tag node's members besides `$t` form part of the stored representation and
travel onto the instance. Only the node's own members are meaningful; inherited
members are not part of the document.

## 3. Module map

### `src/codec/digest.js`

Produces the canonical text of a value tree and hashes it with SHA-256.
Canonical text is defined in `docs/checkpoint-format.md` §5.1. Its defining
property is that it is a function of the tree's *content*, not of the order in
which keys happened to be inserted: canonicalisation is deep, arrays keep their
order, and numbers keep their source text.

The digest describes the stored representation. It is a property of the JSON
tree, not of the runtime objects that revive later produces.

### `src/codec/revive.js`

Walks a parsed tree and replaces tag nodes with instances of registered
classes. A tag node is recognised by its own `$t` member. Resolution goes
through the registry; the node's members are then transferred onto the new
instance.

Two invariants govern this module:

- **Own properties only** (`docs/checkpoint-format.md` §3.3). The reader
  considers only own members of a node, and handling a document never
  modifies a prototype or any object shared between values.
- **Exact tag match** (§4.2). A tag is resolved under the name exactly as
  written.

Revive is also the point at which a document is structurally validated. A
document containing a forbidden member name at any depth — as an object member,
inside `v`, inside nested objects or arrays, or as a tag payload field — is
malformed and is rejected as a whole. The same rule holds for older format
versions, because the tree being validated is the stored one, not only what
remains after migration.

### `src/registry.js`

Maps tag names to constructors. The key used to store a name is the key used to
look it up. Invariants (`docs/checkpoint-format.md` §4.2):

- tag names are case sensitive, so `core.money` and `Core.Money` are distinct;
- the `core.` prefix is reserved for the engine and cannot be registered by a
  third party;
- built-in tags cannot be replaced once installed.

### `src/migrate.js`

Upgrades older checkpoints to the current format version. Each step is a
function from one version's body to the next, applied in ascending order.
Migration runs on the in-memory parsed tree only: it does not rewrite the
stored text and does not affect the stored digest (§5.4).

Migration processes the same untrusted parsed tree that revive later processes,
so it operates under the same structural rules: a forbidden member name at any
level makes the document malformed, whichever stage first sees it.

### `src/store/quota.js`

Implements resource accounting (`docs/restore-policy.md` §2). `walk` performs a
depth-first traversal reporting each node with its depth; `check` validates one
node against a limit set. The limit values are supplied by the caller.

A quota applies to the whole tree: every scalar, array, object and tag node
counts toward `maxNodes`; depth is counted per node with the root at 0; and the
encoded UTF-8 size of the tree is bounded by `maxBytes`. Tag payloads are part
of the counted tree.

### `src/store/restore.js`

Drives the pipeline: parse, resolve configuration, enforce quotas, validate
structure, recompute and compare the digest, migrate older versions, revive.

Configuration is the source of truth for all three limits (§2.1). `DEFAULT_LIMITS`
is a fallback only for keys the configuration omits. Enforcement precedes
revive (§2.3) and covers the entire stored tree.

## 4. Configuration

`config/hydratag.json`:

```json
{
  "formatVersion": 2,
  "limits": {
    "maxNodes": 50000,
    "maxDepth": 32,
    "maxBytes": 4194304
  }
}
```

`formatVersion` is the version a restore targets. `limits` supplies the three
quotas. A caller may pass the parsed configuration directly to
`restoreCheckpoint`.

## 5. Failure modes

A restore distinguishes:

- malformed document (structure, forbidden members) — `CheckpointError`;
- quota violation — `QuotaError` carrying observed and permitted values;
- digest mismatch — `CheckpointError` carrying expected and actual digests;
- unregistered tag — `CheckpointError`.

All are fatal. None is downgraded to a warning.

## 6. Testing strategy

Tests use `node:test` and the standard library only. The suite exercises
normal round trips: a current-version checkpoint, a pure-object tree, a shallow
tree, a nested `core.money` value, and one deeper tree. The remaining
invariants in this document and in the two specification documents are
normative requirements; the suite does not attempt to exhaust them.
