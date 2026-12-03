# Restore policy

This document is normative. It states the resource limits and ordering rules a
conforming restore must follow.

## 1. Scope

A restore turns a stored checkpoint into live values. Because checkpoints may
be large or hostile, restore is subject to quotas that are enforced before any
value is constructed.

## 2. Quotas

### 2.1 Limits come from configuration

Three limits bound a restore:

- **maxNodes** — the total number of nodes in the value tree;
- **maxDepth** — the maximum nesting depth;
- **maxBytes** — the maximum encoded size of the tree, in UTF-8 bytes.

All three are read from the engine configuration under `limits`. The values in
`config/hydratag.json` are the effective limits; a configuration file with
different numbers must yield different enforcement. Built-in defaults are used
only when the configuration omits a key.

Each limit applies to the whole tree and to every node in it. Counting a node
means counting every scalar, every array, every object, and every tag node,
including nested payloads. Depth is counted per node: the root is at depth 0,
its direct children at depth 1, and so on. A node at a depth greater than
`maxDepth`, a tree with more than `maxNodes` nodes, or a tree whose encoded form
exceeds `maxBytes` violates the policy.

Because tags may wrap further values, quota accounting considers the stored
tree, including the contents of tag payloads.

### 2.2 Units

`maxBytes` is measured on the UTF-8 encoding of the tree's JSON
serialisation. `maxNodes` and `maxDepth` are counts.

### 2.3 Enforcement precedes revive

Quota enforcement happens before revive and before migration materialises any
runtime value. A checkpoint that violates a quota is rejected outright; the
implementation may not revive all or part of the tree and check afterwards.

Rejection is a failed restore. It is distinguishable from a malformed document
(§3.3 of the format document) and from a digest mismatch, but all three are
fatal to the restore.

## 3. Ordering

For a single restore, the stages are:

1. parse the document, if it was supplied as text;
2. check quotas over the stored tree;
3. check the document's structure and reject forbidden members (§3.3 of the
   format document);
4. compute the digest over the stored tree and compare it, if a digest is
   present (§5.1–§5.2 of the format document);
5. migrate older format versions to the current one (§5.4 of the format
   document);
6. revive tag nodes into runtime values.

Stages 2–4 all operate on the tree as stored. Stage 5 does not alter what was
checked or digested in stages 3–4.

## 4. Reporting

A successful restore reports the format version that was restored, whether a
migration ran, and the digest comparison result. A failed restore reports which
policy was violated and the observed and permitted values.
