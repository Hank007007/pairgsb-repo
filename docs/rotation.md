# Rotation, revocation and grace

## 4.1 Rotation

Rotation issues a new key and retires the old one. The old record is not
deleted on the spot; it is marked with a `graceUntil` timestamp so that
integrators that have not redeployed yet keep working for a bounded period.

The new key always has a new id. Nothing about the old id is reused.

## 4.2 Grace expiry

A record with a non-zero `graceUntil` is live until that instant and dead
after it. Grace expiry is evaluated against the same clock the verifier uses
for ordinary expiry, and it produces the same `Expired` reason code. There is
no "grace expired but still works" window: at the boundary instant the key is
already dead.

A record without a grace window expires only at `expiresAt`.

## 4.3 Revocation

Revocation is immediate and permanent. A revoked record stays in the index
(it must be distinguishable from a record that never existed, see
`docs/verification.md` §3.3) and reports `Revoked` forever.

Revocation wins over expiry: a key that is both revoked and expired reports
`Revoked`.

## 4.4 Grace bounds

Grace is at most 7 days. A minting request for a grace window longer than
7 days is rejected when the key is minted. It is not clamped down silently and
it is not rejected at verification time — the bad configuration must never
reach a record in the first place.

Grace of zero means "no grace window"; negative grace is invalid.

## 4.5 Peppers

Peppers are HMAC keys used to derive the stored digest. They are configured as
a ring of versions plus an `active` version. New records are minted with the
active version and store its version number alongside the digest.

Old records keep working after a new pepper becomes active because the
verifier uses the version stored on the record. Removing a version from the
ring retires every record minted under it; such records verify as
`PepperGone` — a distinct, fixed reason code — rather than as a wrong-password
outcome.

Rotating a pepper must therefore not silently invalidate the fleet. Either
the old version stays in the ring until every record under it has been
re-minted, or the operator accepts that the affected records report
`PepperGone` until they are re-minted.

## 4.6 Epoch and in-process caches

Each tenant has a monotonically increasing epoch counter. Revoking a key,
rotating a tenant's keys or otherwise invalidating the tenant's records bumps
the epoch.

Any in-process cache of index records is keyed such that a cache entry
carries the epoch under which it was read. Before serving a cached record the
verifier compares that epoch with the tenant's current epoch; a stale entry is
discarded and the record is re-read from the index.

The practical requirement: **after a revoke returns, the next verify in the
same process must observe the revocation.** A cache that outlives a revoke is
a security defect, not a performance tuning question. Restarting the process
is not an acceptable way to observe a revocation.
