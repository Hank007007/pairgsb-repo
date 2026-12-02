# ServiceManifest decode rules

This document is the reference for how a `ServiceManifest` is turned into a
document tree, what keys are accepted, and how keys and scalars are spelled
after normalization. Admission rules live in `admission-policy.md`.

## 1. Document shape

A `ServiceManifest` is a single YAML document whose root is a mapping. One
document per file; multi-document streams are not accepted.

## 2. Node model

The parser produces a node tree. Three node kinds are visible to the rest of
the pipeline: mappings, sequences and scalars. A mapping has ordered pairs, a
sequence has ordered items, a scalar has one value.

Scalars are typed by their spelling when they are unquoted: `null`, `~` and the
empty value are null; `true` and `false` are booleans; decimal integers are
integers; anything with a decimal point or exponent that parses as a float is a
float; everything else stays a string. Quoted scalars are always strings.

## 3. Keys

### 3.1 Key normalization

Key normalization produces the canonical key compared everywhere downstream:

1. surrounding whitespace is removed;
2. runs of `-` or `_` collapse into a single `-`;
3. the result is lower-cased.

Two keys of the same mapping whose canonical forms are equal are a duplicate.
A document containing a duplicate key is rejected; the first offending key wins
as the reported one. Normalization applies to mapping keys at every depth,
including keys inside `labels`, `annotations`, `env` and `securityContext`.
Canonical keys are what the specification names below use.

### 3.2 Unknown fields

The schema in `decode` lists the fields a manifest may carry. In strict mode a
key that is not in the schema is an unknown field. The whole document is
checked before it is used, and every unknown field is reported by its path in
the document (`containers[0].hostNetwork`). A document with one or more unknown
fields is rejected, and the error names each of them.

In non-strict mode unknown fields are ignored: they are not reported, are not
decoded into the `WorkloadSpec`, and do not affect admission.

Unknown-field checking applies to keys only. Free-form mappings whose values
are user data (label, annotation and env values, for example) are not walked
for unknown fields; only their keys are normalized.

## 4. Anchors, aliases and merge keys

### 4.1 Expansion

An alias substitutes a copy of its anchored node. Expansion is recursive, so a
node that both contains an alias and is referenced by one is copied into every
position that reaches it. Aliases may appear in mapping values, sequence items
and flow collections.

A merge key `<<` inside a mapping takes a mapping, or a sequence of mappings,
as its value. Entries from the merge source(s) become defaults: keys written
explicitly in the mapping win, and when several merge sources define the same
key the first source wins.

### 4.2 Expansion budget and cycles

Expansion must be bounded. The budget is counted in expanded nodes, where every
node produced by expansion counts once: the document root, each mapping, each
sequence, each scalar, and each copy made for an alias. The limit is **10,000
nodes per document**, accumulated across the whole expansion; it is not a
per-anchor or per-depth allowance. A document whose expansion would exceed the
limit is rejected with an error that says the budget was exceeded.

An alias chain that reaches itself, directly or through intermediate anchors,
is a cycle and has no finite expansion. The loader must detect the cycle and
reject the document, naming the alias involved. A cycle must not be allowed to
run until the node budget happens to trip, and must never hang or exhaust
memory.

The budget applies to the document as given to the loader. Each file (base or
overlay) gets its own budget; overlays do not share a budget with the base.

## 5. Scalars

### 5.1 Scalar normalization

Where the specification compares scalar values (for example the admission
checks on image references), comparison is made on the normalized spelling:
surrounding whitespace and quotes removed, internal whitespace runs collapsed
to one space, and the result lower-cased.

### 5.2 Numbers and booleans

`replicas` and `port` accept an integer or a string containing one. Boolean
fields accept `true`/`false` in any case, and the spellings `yes`/`no` and
`on`/`off`.

## 7. ServiceManifest schema

The canonical fields of a `ServiceManifest` are:

| Canonical field | Meaning |
| --- | --- |
| `name` | workload name |
| `namespace` | target namespace |
| `service-account` | service account name (also accepted as `serviceaccountname`) |
| `replicas` | replica count |
| `labels` | workload labels |
| `annotations` | workload annotations |
| `security-context` | pod security context |
| `containers` | list of containers |

Container fields: `name`, `image`, `command`, `args`, `env`, `ports`,
`resources`, `security-context`. Port fields: `name`, `port`, `protocol`.
Resource fields: `cpu-request`, `cpu-limit`, `memory-request`,
`memory-limit`. Security context fields: `run-as-user`, `run-as-non-root`,
`read-only-root-filesystem`, `privileged`, `allow-privilege-escalation`.

A field that is absent is left at its zero value. A field with the wrong shape
(for example a sequence where a mapping is required) is a manifest error.
