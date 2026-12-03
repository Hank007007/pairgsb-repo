# Gateway operations

This document covers the parts of the gateway that sit outside the filter
language: the compiled-query cache and the audit trail.

## 5. Compiled-query cache

### 5.1 Scope

Compiled queries are cached in process. A cache entry is keyed by the tenant,
the collection, and the canonical filter (§5.7). Entries are never shared
between tenants, even when the filter text and collection are identical.

### 5.2 Hit semantics

A cache hit returns the compiled query without recompiling it. Tenant policy is
applied before a compiled query is stored, so a hit is served only to the
tenant that produced it.

Two filters that are semantically identical after canonicalization — including
the nested `$eq` equivalence in `query-filter.md` §4.2 — must resolve to the
same key within one tenant and collection, and must therefore compile once.

### 5.3 Miss semantics

On a miss the filter is validated, compiled, audited, and stored. A filter that
fails validation is neither compiled nor cached.

### 5.4 Invalidation

Cache entries are dropped when the process exits. There is no cross-process
cache.

### 5.5 Key stability

The key must depend only on the tenant, collection, and canonical digest. Key
order and other presentation differences that canonicalization removes must not
affect the key.

### 5.6 Key scope

A key must not be usable by a tenant other than the one that produced it. The
tenant id is part of the key material; a key drawn from collection and filter
alone is not sufficient, because the same collection and filter can be issued
by two tenants with different policies.

### 5.7 Cache key

The cache key is derived from exactly three inputs:

1. the tenant id;
2. the collection name;
3. a digest of the canonical filter form defined in `query-filter.md` §4.1.

Any two queries that agree on all three inputs share an entry; any two that
disagree on at least one must not.

## 7. Audit trail

### 7.1 One query, one line

Every query that reaches the driver, whether compiled or served from cache,
produces exactly one audit line. A rejected query produces an error to the
caller and no audit line.

### 7.2 Line format

Each line has the form:

```
tenant=<tenant> collection=<collection> filter=<json>
```

Fields are separated by single spaces. `<json>` is the canonical filter
rendered in compact JSON. Lines are appended in the order queries complete.

### 7.3 Tenant and collection fields

Tenant ids and collection names are drawn from a restricted alphabet
(`A-Za-z0-9._-`). They are written verbatim and never contain whitespace, so
they cannot break the line format.

### 7.4 String escaping

The audit sink is line-oriented. A filter value must never be able to end or
forge a line.

- Within `filter=<json>`, string values and object keys are encoded so that the
  rendered document is valid JSON on one physical line.
- Control characters — `U+0000` through `U+001F` — appear as JSON unicode
  escapes with lowercase hex digits (for example `\u001f`). This includes
  newline, carriage return, and NUL.
- `"` and `\` are escaped as `\"` and `\\`.
- No raw line terminator byte may appear anywhere in a line before the
  terminating `\n`.

After decoding the `filter=` field as JSON, string values are byte-for-byte
identical to the canonical filter's values. Escaping is lossless.

A rejected query is never written; a written line always describes a query the
driver accepted.
