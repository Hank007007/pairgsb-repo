# Lease and Cache

Vault secrets are not immutable. Dynamic credentials expire, and even static KV
values may rotate. The cache and the renewal sweep exist to serve a fresh-enough
value quickly without ever serving a credential that Vault considers dead.

## 4.2 Cache keys

A cache entry is keyed by the full identity of the reference:

```
tenant + "|" + mount + "|" + path
```

All three components are present, always. Because tenant is part of the key, two
tenants reading the same mount and path occupy two distinct entries and can never
observe each other's value. Because mount is part of the key, two mounts that
happen to share a path are also distinct. The path component is the normalized
path from `ref-format.md`, joined with `/`.

A key that omits any component is wrong even if nothing in a single-tenant test
notices.

## 4.4 Read-side expiry and stale-once

An entry caches a value until it is no longer fresh. Freshness is measured from
the start of the lease:

- The entry is **fresh** until `issuedAt + leaseDuration - 30s`.
- At or after that instant the entry is **stale** and must not be served from
  cache; the next read goes back to Vault.

The 30 second margin exists so that a value is refreshed before Vault itself
considers the lease over; it is not a property of the lease and does not change
the lease's own lifetime.

If a read finds a **static** entry stale and the renewal attempt fails, the old
value may be used **at most one time**, and only if the value has not yet passed
the lease's actual end. A second read must not receive the same stale value. "At
most one use" means the first failing read may return the stale value and mark it
as spent; subsequent reads must either renew successfully or fail. An entry that
has passed its actual lease end is never returned, not even once.

The stale-once allowance does **not** apply to dynamic credentials. A dynamic
credential whose renewal fails is governed by §4.6 and the read raises an error;
it is never served from a failed renewal, not even once.

## 4.6 Dynamic credential renewal

Dynamic credentials (database users and similar one-shot accounts) are renewed
ahead of expiry, not at expiry.

- The renewal decision is time-proportional: with `expiresAt` the credential's
  expiry, `issuedAt` its start, and remaining time below 20% of the original
  lifetime, the credential is **due** for renewal. Formally, `shouldRenew` is true
  when `(expiresAt - now) <= 0.20 * (expiresAt - issuedAt)`.
- A fixed countdown threshold (for example "60 seconds left") is not this rule;
  it renews a short-lived token too late and a long-lived one needlessly early.
- When renewal is due and the renewal request **fails**, the failure must
  propagate. `readSecret` must raise an error; it must not return the old
  credential as if nothing happened. Silently returning a credential that is
  about to die is how an entire fleet loses its database connections at once.
- When renewal succeeds, the entry's expiry is updated in the cache to the new
  lease's `expiresAt` (and its freshness window moves with it). The next
  `shouldRenew` evaluation and the next cache read both observe the new value. A
  renewed entry whose cache still records the old expiry is treated as not
  renewed.

The background sweep calls `renewDue` periodically; it visits every entry, renews
those where `shouldRenew` is true, and surfaces failures rather than counting
them as successes.

## 4.8 Logging

The structured log record for a read contains:

- the reference string as written by the caller (the whole `vaultpin://…` value);
- the tenant;
- the outcome (served, renewed, denied, failed) and, where applicable, the mount
  and path;
- non-secret metadata such as the lease id and expiry.

It **must not** contain any field name or value from the secret payload. Values
from the secret are never logged, never placed in a `detail` or diagnostic field,
and never serialized as a whole. `JSON.stringify(secret)` and any substring of it are
equally forbidden. If a log line is written, someone reading it learns that a read
happened and by whom — never what was read.
