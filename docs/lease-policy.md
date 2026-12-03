# credparcel Lease Policy

credparcel is the credential lease proxy used by internal services. A caller
presents a role and asks for a set of scopes. The proxy issues a **lease** that
bounds how long the credential may be held, and a **credential** carrying the
effective scopes. Leases can be renewed, revoked by lease id, or revoked in
bulk by subject. An in-memory cache sits in front of the backend to cut down
on backend calls.

This document describes required behaviour. It deliberately does not describe
how any of it is implemented.

## 1. Concepts

- **Role** — a named permission profile. Each role declares the scopes it may
  ever cover, and a maximum lifetime (`max_ttl`) for any lease it grants.
- **Scope** — a single permission token such as `read:invoices`.
- **Subject** — the identity the credential is issued to. A subject can hold
  several leases at once, possibly for different roles.
- **Lease**  `(lease_id, subject, role, scopes, issued_at, expires_at)`.
- **Credential version** — an opaque token that changes every time the
  backend re-mints the underlying credential for a lease. Two credentials
  with different versions are different credentials even if everything else
  matches.

Time is always supplied explicitly by the caller as a UTC `datetime`; the
proxy never reads the system clock. All instants are timezone-aware and all
durations are `datetime.timedelta`.

## 2. Issuance

### §2.1 — TTL is capped by the role

A request carries `role`, `subject`, `scopes`, and `requested_ttl`. The
effective TTL is the smaller of `requested_ttl` and the role's `max_ttl`.
Requesting more than the role allows is not an error; it is clamped. The
lease's `expires_at` is `issued_at + effective_ttl`.

Requested scopes are narrowed against the role's declared scope set: the
issued lease and credential carry only requested scopes the role actually
covers. A request whose scopes fall entirely outside the role's set is
rejected.

## 3. Renewal

### §3.2 — Renewal extends, never shortens

A renewal request carries a `requested_ttl` and, optionally, a set of scopes.
The new `expires_at` is the later of the current `expires_at` and
`now + requested_ttl`, except as constrained by §3.4. A renewal must never
move `expires_at` backwards. `issued_at` is immutable for the life of the
lease.

### §3.4 — Renewal cannot outlive the role ceiling

The absolute ceiling for a lease is `issued_at + role max_ttl`. A renewal whose
resulting `expires_at` would fall beyond that ceiling is rejected with
`ttl_exceeds_ceiling`; the lease is left untouched. A lease already at the
ceiling therefore cannot be extended further — renewing in small increments
must not keep a lease alive forever. A renewal that lands exactly on the
ceiling is allowed.

### §4.2 — Renewal may only narrow scopes

If a renewal request carries scopes, the resulting scope set is the
intersection of the lease's current scopes and the requested scopes. Renewal
can never add a scope the lease did not already have. A renewal request whose
scopes are not a subset of the current scopes is rejected in full; no partial
application is allowed.

## 4. Revocation

### §5.3 — Both revocation paths take effect

- `revoke_lease(lease_id)` invalidates exactly that lease.
- `revoke_subject(subject)` invalidates every active lease held by that
  subject.

Both return successfully when they match at least one lease. Once revoked, a
lease is unusable: every subsequent request for its credential fails,
regardless of whether the credential is still within its TTL.

## 5. Credential resolution

### §6.1 — Every read path checks revocation

There is more than one path to a credential: the direct backend path and the
cache path. Revocation is checked on **all** of them. A cache hit may never
serve a credential for a revoked lease. It does not matter how recently the
entry was written or whether the backend would still return data — if the
lease is revoked, resolution fails.

### §6.4 — Cache entries are keyed by everything that affects the answer

A cached credential is only valid for the exact combination it was produced
for. The cache key must incorporate the lease id, the effective scope set,
and the credential version. In particular:

- After a renewal narrows the scope set, a lookup for the lease must not
  return the credential minted for the wider set.
- After the backend re-mints the credential (new credential version), a
  lookup must not return the older credential.

Cache entries are per-process and need not survive a restart. They are an
optimisation only; a stale or missing entry must never change the observable
behaviour of the proxy.

## 6. Error reporting

Invalid requests raise `LeaseError` with a stable machine-readable `code`
(`unknown_role`, `scope_not_permitted`, `unknown_lease`, `lease_expired`,
`lease_revoked`, `ttl_exceeds_ceiling`, `scope_widening`). Callers rely on
these codes; they are part of the public surface.
