# Incidents

Three incidents motivated the rules in the other documents. Each entry records
what was observed and which clause now prevents it.

## I-1 — Cross-tenant cache hit

Service B read service A's database connection string. Both services use a mount
and path with the same names; the lease cache stored entries under a key built
only from the path, so B's lookup landed on A's entry. The tenants were different
and the values were different, but the key did not say so.

Prevention: the cache key includes tenant, mount and path (`lease.md` §4.2). Two
tenants never share an entry, and invalidation by tenant prefix leaves other
tenants' entries intact.

## I-2 — Traversal out of a granted mount

A reference of the form `vaultpin://acme/apps/billing/../shared/x` reached a
secret under a different mount. The segment `..` was not rejected during parsing,
and the wildcard matcher treated `apps/*` as covering arbitrarily deep paths, so
the reference both parsed and authorized.

Prevention: `..`, `.`, empty segments and encoded equivalents are rejected by the
reference parser (`ref-format.md` §2.1/§2.3), and wildcards match a bounded number
of segments (`access.md` §3.3). A `..` reference never reaches authorization, and
`apps/*` does not cover `apps/billing/extra`.

## I-3 — Swallowed renewal failure

During a Vault disruption, renewal requests failed. The lease manager caught the
failures and continued, and reads kept returning the cached credentials. Two
hours later every dynamic database account expired at once and every process
lost its database connection.

Prevention: a failed renewal is an error, not a no-op (`lease.md` §4.6). Reads of a
dynamic credential whose renewal failed raise an error rather than returning a
soon-to-die value. A successful renewal writes the new expiry back to the cache so
the next decision uses the new lease, not the old one.
