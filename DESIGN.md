# dollarveil design notes

dollarveil is a query gateway in front of a document database. Business
services hand it filters built from end-user input as JSON; the gateway
parses the document, applies the tenant's policy, compiles the filter for the
storage driver, caches compiled queries per tenant, and appends an audit line.

The normative rules live in two documents and both must be read together:

- [`docs/query-filter.md`](docs/query-filter.md) — wire format, depth and size
  limits (§2.1), field-name rules (§3.1), operator allowlist (§3.2), canonical
  form (§4), `$`-prefixed string values (§5.1).
- [`docs/ops.md`](docs/ops.md) — cache key (§5.2), cache semantics (§5.3),
  audit line format and escaping (§7).

This note describes how the pieces fit. It deliberately does not prescribe
implementations; the requirements are stated in the documents above.

## Pipeline

A single query moves through four stages, in this order:

1. **Parse** — the raw bytes become an ordered tree. The wire format preserves
   object key order, and the parser is the only component that sees the
   original bytes. Structural limits and field-name rules apply here; a
   document that violates them never produces a tree.
2. **Validate** — the tree is checked against the tenant policy. Validation
   covers the entire tree, including array elements, and covers the same tree
   that later reaches the driver.
3. **Compile** — the driver receives the filter and returns a query string.
4. **Record** — the canonical form is written to the audit sink; the compiled
   query and its key are stored in the tenant-scoped cache.

The cache is consulted between validation and compilation. A hit skips
compilation but not auditing.

## Tree representation

`internal/filter` owns the ordered tree. `Value` carries the JSON kind, the
literal text of numbers, decoded string contents, and — for containers — the
ordered children. Objects keep `Member{Key, Value}` pairs so that key order is
available to every downstream stage.

`DecodeFilter` is the only entry point for wire bytes. Its signature takes the
raw document and returns a `*Value`; it is the place where everything that
depends on the original encoding is enforced.

## Canonical form

`filter.Canonical` produces a deterministic tree for hashing. The canonical
form exists for the cache and the audit trail, not for validation. It orders
object members deterministically and rewrites the nested `$eq` shorthand so
that semantically identical filters converge on one cache key.

`filter.Format` renders a tree back to compact JSON. It is shared by the cache
key derivation and the audit writer so that the digest and the audited line
describe the same bytes.

## Validation

`filter.Check` walks a tree and applies the policy. The policy carries
tenant-specific switches for the operators that are policy-controlled.

Validation is called with the tree that will be compiled. Anything that
drops, rewrites, or reorders members before validation changes what the policy
sees; the gateway must not let the audited or canonical form become the
subject of validation while a different tree is compiled.

## Compilation

`internal/query.Compile` is the gateway-level entry point: it applies the
policy and delegates to a `Driver`. The driver interface is stable; the text
driver in the same package renders a readable pseudo-query and stands in for a
real storage driver.

## Cache

`internal/cache.TenantKey` derives a cache key from the tenant id, the
collection name, and the canonical digest (the three inputs of ops.md §5.7);
`internal/cache.Key` keeps the collection-scoped form of the same digest.
`cache.Store` is a mutex-guarded map of key to compiled query. Tenants never
share entries.

## Audit

`internal/audit.Writer` appends one line per query to an `io.Writer`. The
line carries tenant, collection, and canonical filter. The sink is
line-oriented and the writer is responsible for keeping each query on exactly
one physical line.

## Command

`cmd/gateway` wires the policy, driver, cache, and audit writer together. It
reads a filter from a file or stdin, prints the compiled query to stdout, and
writes the audit line to stdout as well. The tenant policy's strict switch is
read from `DOLLARVEIL_STRICT` and defaults to off.

## Packages

| package | role |
|---|---|
| `internal/filter` | ordered tree, parser, policy, canonical form, rendering |
| `internal/query` | policy-gated compilation and the driver interface |
| `internal/cache` | tenant-scoped compiled-query cache and key derivation |
| `internal/audit` | line-oriented audit writer |
| `cmd/gateway` | composition root |
