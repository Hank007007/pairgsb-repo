# Design

This document is the end-to-end picture. It restates the contract from the
authoritative documents (`ref-format.md`, `access.md`, `lease.md`) as one ordered
pipeline and lists the invariants the pipeline must preserve. It is
behavior-only: it does not prescribe data structures or code.

## Pipeline

A read is a single pass through seven stages:

```
parse → normalize → authorize → cache lookup → fetch or renew → project fields → log
```

1. **Parse.** Turn the `vaultpin://…` string into `{ tenant, mount, path }`.
   Reject anything that does not satisfy `ref-format.md` §2.1.
2. **Normalize.** Decode percent-escapes, then re-apply every rule to the decoded
   text (`ref-format.md` §2.3). A reference that is invalid before or after
   decoding is rejected here, before authorization is consulted.
3. **Authorize.** Check the reference's tenant against the caller's tenant and
   the reference's mount against the caller's grant patterns (`access.md` §3.1,
   §3.3). Denials are uniform (`access.md` §3.5). This stage runs on every read,
   cache hit or not.
4. **Cache lookup.** Build the key `tenant|mount|path` (`lease.md` §4.2) and
   return a hit only if the entry is fresh (`lease.md` §4.4).
5. **Fetch or renew.** On a miss, or a stale dynamic credential, ask Vault. If a
   dynamic credential is due for renewal (`lease.md` §4.6) and renewal fails, the
   read fails; it does not fall back to the cached value.
6. **Project fields.** Return only the field names the caller asked for. The full
   secret payload does not leave this stage.
7. **Log.** Emit the reference, the tenant, the outcome and non-secret metadata.
   No secret field name or value is emitted (`lease.md` §4.8).

## Invariants

These hold for every read, not just the happy path:

- **I1 — Reject-before-authorize.** A malformed, unnormalized, or traversal-bearing
  reference never reaches authorization. `..`, `.`, empty segments, encoded
  equivalents of any of those, over-long paths, and tenant/mount characters
  outside `[a-z0-9-]` are all parse failures.
- **I2 — Tenant is checked on every read.** A reference for tenant X is only
  readable by a caller whose tenant is X. No path through the code skips this.
- **I3 — Wildcards are bounded.** `*` is exactly one segment, `**` is one or
  more, literals are exact, and nothing is an implicit prefix. A grant of
  `apps/*` does not reach `apps/billing/extra`.
- **I4 — Denials are indistinguishable.** Tenant mismatch and mount mismatch
  produce the same code and the same message, with no tenant or mount text in
  them.
- **I5 — Keys include tenant.** Two tenants reading the same mount/path have two
  entries and neither can observe the other's value. Prefix invalidation is
  tenant-scoped.
- **I6 — Freshness has a margin.** An entry stops being served from cache 30
  seconds before its lease ends, not at the lease end.
- **I7 — Dynamic renewal is proportional and loud.** Renewal is due at 20%
  remaining, a failed renewal is an error, and a successful renewal updates the
  recorded expiry.
- **I8 — Output is projected.** The returned object contains only requested
  fields; nothing else from the secret is attached.
- **I9 — Logs are metadata only.** No secret value or serialized secret appears
  in any log record.

## Ordering constraints

A few orderings are load-bearing and are called out because reversing them
reintroduces a whole class of defect:

- Normalization precedes validation-of-decoded-text and both precede
  authorization. Validating only the literal form lets encoded traversal through;
  validating only the decoded form lets a literal `..` through if decoding is ever
  partial.
- Authorization precedes the cache. Serving from cache first means a revoked
  grant keeps working until the entry expires.
- Renewal failure precedes value selection. Choosing the cached value before
  knowing whether renewal succeeded means a dead credential is served.

## Boundaries

- Only Node's standard library is used. The Vault transport is injected; the
  fixtures provide a fake client with the same shape as the real one.
- Tests exercise the read path and the cache/renewal primitives with constructed
  references, grants and fake responses. They do not contact Vault.
