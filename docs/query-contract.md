# Query Contract

This document defines the behaviour the graph query gateway is expected to
provide. It describes requirements, not implementation. All section numbers
are stable references used by the test suite and by review notes.

## 1. Scope

The gateway accepts a structured query object from a client, compiles it into
Cypher text plus driver parameters, and executes it through a Neo4j driver.
Two entry points exist:

- `POST /query` — one query object per request.
- `POST /batch` — an array of query objects per request.

A query object has the following shape:

```json
{
  "label": "Person",
  "relType": "KNOWS",
  "direction": "out",
  "props": { "name": "Alice", "address.city": "Berlin" },
  "orderBy": "name",
  "order": "desc",
  "limit": 25,
  "skip": 0
}
```

`label` is required. All other fields are optional. `direction` is `in` or
`out`; `order` is `asc` or `desc` (default `asc`).

## 2. Identifiers

### 2.1 Values vs. identifiers

Values supplied by the client for property comparisons (`props` values),
pagination (`limit`, `skip`), and ordering direction are **values**. They must
never be interpolated into Cypher text.

Identifiers supplied by the client describe the shape of the query: node
label, relationship type, property name (including dotted property paths),
and sort field. Identifiers are the only client input that may appear
verbatim in Cypher text, and only after passing the grammar in §2.2.

### 2.2 Identifier grammar

- A node label must match `[A-Za-z_][A-Za-z0-9_]*`.
- A relationship type must match `[A-Za-z_][A-Za-z0-9_]*`.
- A property name may be a dotted path. Each dot-separated segment must match
  `[A-Za-z_][A-Za-z0-9_]*`. The path separator is `.`; no segment may be
  empty.
- The same rule applies to `orderBy`.

Any identifier that fails this grammar must be rejected with HTTP 400 before
any Cypher is produced or sent to the driver. This includes input containing
backticks, whitespace, parentheses, brackets, `//`, comment markers, or any
other Cypher metacharacter.

## 3. Values and parameters

### 3.1 Parameter binding

Every value supplied by the client must be passed to the driver as a bound
parameter. Property values, `LIMIT`, and `SKIP` are all parameters.

Property values must round-trip exactly as data, including strings that
contain single quotes, backslashes, `//`, or any other text that would be
meaningful in Cypher.

### 3.2 Pagination

`limit` and `skip` must be integers. `limit` must be in the range `1..1000`;
`skip` must be in the range `0..1000`. Values that are not integers, are
negative, or exceed the upper bound must be rejected with HTTP 400. Valid
values must appear in the compiled Cypher as parameter placeholders, not as
literals.

When `limit` is absent the gateway applies its default page size; when `skip`
is absent the gateway applies a default offset. Defaults must also be in
range and parameterized.

## 4. Tenant scoping

### 4.1 Multi-tenancy

The graph stores nodes for many tenants. Every read must be restricted to the
tenant that owns the session.

### 4.2 Source of the tenant

The tenant identity comes exclusively from the authenticated session. A
`tenant` field or parameter supplied in the request body must be ignored.

### 4.3 Server-side injection and parameters

The tenant predicate must be injected by the server and must be expressed as
a bound parameter. It must not be interpolated into the Cypher text. Tenant
scope must be present on every compiled query that can return nodes.

### 4.4 Single and batch consistency

For the same query object, the single-entry and batch-entry paths must produce
the same scoped Cypher and parameters, including the tenant parameter.

## 5. Batch entry point

### 5.1 Identical rules

Every query in a batch must go through exactly the same validation, tenant
scoping, and parameter binding as a query submitted to the single-entry point.
A batch must not accept a query the single-entry point would reject, and must
reject a query the single-entry point would reject.

### 5.2 Reporting

The batch response reports a result per query, in request order.

## 6. Compilation cache

### 6.1 Purpose

The cache stores compiled output (Cypher text and parameters) keyed by the
inputs that determine that output.

### 6.2 Key composition

A cache key must include at least:

- the tenant identity,
- the structure of the query object (that part of it which affects compiled
  output), and
- a hash of the final compiled Cypher text.

Two requests from different tenants must never share a cache entry. Two query
objects with different structure must never share a cache entry. Because the
final text is part of the key, changing scope or binding rules produces new
keys, and entries created under an earlier compilation rule cannot be served
to a request compiled under the current rule.

### 6.3 Single and batch

The single-entry and batch-entry points use the same cache. An entry is valid
only for the tenant and compiled text it was created for.

## 7. Errors

### 7.1 Validation errors

Rejected input returns HTTP 400 with a descriptive message about the field
that failed.

### 7.2 Authentication

Requests without a valid session return HTTP 401.

### 7.3 Driver errors

Driver or backend failures return HTTP 500 (or the driver's status when one is
applicable) without leaking internals.

### 7.4 No Cypher in error responses

Error responses must not contain the compiled Cypher text. A backend error
that quotes the failing statement must be sanitized before it is returned to
the client. Client-supplied text may be echoed only in the validation message
for the specific field, and must not be assembled into a copy of the query.

## 8. Execution

Compiled Cypher and parameters are handed to the driver as separate
arguments. The gateway must not concatenate parameter values into the Cypher
text at any point, including for logging, caching, or error reporting.
