# yamlgrit design

`yamlgrit` is the loader the internal release platform uses for
`ServiceManifest` files. This document describes the architecture, the
contracts between packages, and the behaviour the loader is expected to
provide. It intentionally describes requirements, not an implementation.

## 1. Problem

A team submits one YAML manifest describing a service. The platform must turn
it into a `WorkloadSpec` it can hand to the scheduler. Before dispatch it runs
admission checks, and it lets the owning team supply an overlay per environment
that layers on top of the platform's base manifest.

The manifest format supports YAML anchors, aliases and merge keys because teams
reuse common fragments. Overlays are ordinary manifests as well, so they are
decoded through the same path.

## 2. Pipeline

The stages, in order:

```
file ──► yaml.Parse ──► decode.ExpandAliases ──► decode.CheckUnknownFields
     ──► normalize.NormalizeKeys ──► decode.DecodeSpec ──► policy.Check?
```

For a release with overlays the full flow is:

```
base file ──┐
overlay 1 ──┼─► decode ──► overlay.ApplyOverlays ──► decode.DecodeSpec
overlay N ──┘                                          │
                                                       ▼
                                                  policy.Check
                                                       │
                                                       ▼
                                                   dispatch
```

Decoding happens per file and is self-contained. Merging happens on decoded
trees, so the same normalization and schema rules apply to base and overlays
alike. Admission and dispatch see the merged result.

## 3. Packages

### `internal/yaml`

A parser for the YAML subset the platform accepts: block mappings and
sequences, plain and quoted scalars, flow sequences, anchors, aliases, merge
keys and comments. Anchored nodes are linked to their aliases during parsing;
the parser does not expand them.

This package is about syntax only. It does not normalize keys, does not know
the manifest schema, and does not enforce size limits on expansion.

### `internal/decode`

Owns document semantics:

- `ExpandAliases` materialises the document tree. Every alias is replaced by a
  fresh copy of its anchored node. Merge keys are resolved at this point:
  explicit entries win, then merge sources in order. The result is an ordered
  tree (`internal/tree`) so duplicate keys and merge order are visible.
- `CheckUnknownFields` compares the tree against `ServiceManifestSchema` when
  strict mode is on.
- `NormalizeKeys` (in `internal/normalize`) rewrites mapping keys to canonical
  form and rejects collisions.
- `DecodeSpec` projects a normalized tree onto `spec.WorkloadSpec`.

Expansion is the only unbounded-by-input operation in the system, so it carries
a document-wide budget and must reject reference cycles. Requirements for both
are in `docs/decode-rules.md` §4.2.

### `internal/normalize`

Pure functions over keys and scalars. `Key` defines the canonical key;
`NormalizeKeys` walks the tree and applies it. Duplicate detection is defined
on canonical keys, not on the spelling in the file (`docs/decode-rules.md`
§3.1). `Scalar` defines the canonical scalar used where the policy compares
values.

### `internal/tree`

An ordered generic document tree: mappings keep every pair in source order,
which lets later stages tell which entries were written explicitly and which
came from a merge. A mapping may carry the same key more than once at this
stage; lookup takes the last occurrence.

### `internal/overlay`

Merges trees. The merge is defined over canonical paths, and a set of paths is
owned by the platform: an overlay may not change them (`docs/admission-policy.md`
§7.2). Merging produces the document that is decoded for dispatch.

### `internal/policy`

Admission rules over a `WorkloadSpec` (`docs/admission-policy.md` §8). All
violations are collected before returning.

### `internal/spec`

`WorkloadSpec` and its nested types. This is the scheduler-facing contract;
decode and policy both depend on it.

### `cmd/load`

Command line entry point. Flags are fixed: `-manifest`, `-overlay` (repeatable),
`-strict`, `-json`. Exit codes: 0 accepted, 1 manifest/admission error, 2 usage.

The command wires the stages in order: decode every file, merge, then admit,
then dispatch. That ordering is itself part of the specification
(`docs/admission-policy.md` §7.1).

## 4. Behavioural contract

The following invariants are what callers rely on. The normative wording lives
in the two specification documents; this is a summary for orientation.

1. **Keys.** Every key is normalized the same way at every depth. Two keys that
   normalize to the same string in one mapping make the document invalid.
2. **Unknown fields.** In strict mode every key outside the schema is reported
   by path and the document is rejected. Non-strict mode ignores them entirely.
3. **Aliases.** Expansion is finite: a document-wide budget of 10,000 expanded
   nodes, accumulated across the whole document, and a cycle check that rejects
   self-referential aliases before they can run away.
4. **Merge keys.** They provide defaults; explicit keys and earlier merge
   sources win.
5. **Protected fields.** `service-account`, `security-context`,
   `containers[].image` and `containers[].security-context` are set by the
   platform base only. Overlay values at those paths never reach the merged
   document, including when the base does not set them.
6. **Order.** Admission runs on the merged document, and that same document is
   what dispatch receives. An overlay that makes a workload inadmissible cannot
   slip past admission by being merged after the check.
7. **No partial dispatch.** Any error in decoding, merging or admission stops
   the release; nothing is dispatched.

## 5. Errors

Errors are values returned up the stack and printed by the CLI. Decoding errors
name the line where possible; schema, duplicate-key, budget and cycle errors
describe the offending key or alias. Admission errors list every violation.

## 6. Testing strategy

The baseline suite covers the ordinary path: flat manifests, small alias
graphs, merge keys, per-field decoding, overlay merging of unprotected fields,
and the admission rules. The specification's edge cases (budget, cycles,
unknown fields, normalization collisions, protected paths, stage ordering) are
the contract that the implementation is measured against.
