# credparcel — Design

## Purpose

credparcel is a small lease proxy for internal services. A service asks for
short-lived credentials by role; credparcel decides how long the credential
may live, which scopes it carries, and when it stops working. It exists so
that no service has to hold a long-lived secret of its own.

## Components

| Module | Responsibility |
|---|---|
| `credparcel/policy.py` | Role definitions, scope narrowing, role TTL ceilings. |
| `credparcel/leases.py` | Lease lifecycle: issuing new leases, renewing existing ones. |
| `credparcel/revoke.py` | Revocation by lease id and by subject. |
| `credparcel/cache.py` | In-process credential cache. An optimisation in front of the backend, never a source of truth. |
| `credparcel/service.py` | The public façade: `issue`, `renew`, `revoke_lease`, `revoke_subject`, `resolve`. |
| `credparcel/backend.py` | Stand-in for the upstream credential service: mints credentials and tracks their versions. |

`service.py` is the only module callers should import. Everything else is an
internal detail.

## Data model

`Lease` is an immutable description of a granted lease: id, subject, role,
effective scopes, `issued_at`, `expires_at`, and the credential version the
backend last minted for it. Renewal produces a *new* `Lease` value with a new
expiry and possibly a narrower scope set; `issued_at` and `lease_id` never
change.

## Roles

Roles are static. Each role names the full set of scopes it may cover and the
longest lease it may grant. A role's scope list is a ceiling, not a default:
callers still have to ask for what they need, and only the intersection of
what they asked for and what the role covers is issued.

## Clock

Every public operation takes the current instant and every stored instant is
an explicit `datetime`. The proxy does not read the wall clock, which keeps
every behaviour reproducible in tests and lets callers reason about time
without sleeping.

## Correct behaviour, by area

### Issuance

A lease's lifetime is the caller's request, clamped to the role's maximum.
Asking for too long is silently shortened; asking for scopes the role does
not cover is narrowed. The resulting lease and credential are consistent with
each other and with the role definition. See §2.1.

### Renewal

Renewal is how a well-behaved client keeps a lease alive while it is still
working. It is bounded on two axes at once:

- **Time** — a renewal moves `expires_at` forward, but never beyond the
  lease's absolute ceiling (`issued_at + role max_ttl`). A renewal whose
  result would exceed the ceiling is refused, not quietly clamped, and the
  lease is left exactly as it was. Renewing repeatedly therefore converges on
  the ceiling and then stops. See §3.2 and §3.4.
- **Scope** — a renewal may carry a scope set to voluntarily give permissions
  back. It may never add one. A request that tries to widen is refused as a
  whole rather than partially applied. See §4.2.

The natural way to think about it: renewal is a ratchet. Time only ratchets
forward up to a hard stop; permission only ratchets down.

### Revocation

Revocation is immediate and total. Revoking one lease affects that lease;
revoking a subject affects all of that subject's leases that have not already
expired. Both are idempotent in the sense that repeating a successful
revocation is not an error provided the lease still exists. See §5.3.

### Resolution and caching

`resolve` is the only way to obtain a credential. It must behave identically
whether or not the cache has an entry: a revoked lease never resolves, an
expired lease never resolves, and the credential returned is always the one
belonging to the lease's current scope set and current credential version.
The cache exists purely to avoid a backend round-trip in the common case;
when in doubt, it is safer to miss than to return something stale. See §6.1
and §6.4.

## Failure model

Invalid operations raise `LeaseError` with a stable code (see the policy
document). The service layer validates before mutating state: a rejected
renewal leaves the lease exactly as it was.

## Testing posture

The shipped test suite exercises ordinary issuance, ordinary renewal, and
ordinary resolution.
