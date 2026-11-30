# Design

This document describes what keymint is supposed to do. It is a design
statement, not an implementation guide: the normative rules live in the five
specification documents, and this text points at the shape of the system that
satisfies them.

## Components

keymint is a library plus a thin HTTP daemon.

- **apikey** turns a presented string into fields (`Parse`) and derives the
  stored digest (`Digest`, `VerifyDigest`). A digest is an HMAC over the
  secret, keyed by pepper material. Nothing else about the secret survives a
  request.
- **store.Index** is the record table, keyed by `(env, id)`, plus a per-tenant
  epoch counter and an in-process read cache.
- **policy** decides whether a set of granted scopes covers a set of needed
  scopes.
- **verify.Verifier** is the pipeline the gateway calls. It owns the decision
  order and the audit write.
- **audit.Log** is an append-only sink for one line per verify call.
- **mint** issues keys: it generates an id and a secret, computes the digest
  under the active pepper, and returns the presented string exactly once.

## The decision

A verify call walks the checks in the order fixed by `docs/verification.md`
§3.1: parse, shape, lookup, digest, revocation, expiry (including rotation
grace), scopes. The first check that fails produces the reason code and ends
the call. Success produces an identity and an audit line whose reason is
`allow`.

The order matters in three independent ways:

1. Shape failures never touch the index. A malformed key is a client bug, and
   looking it up would answer a question the client did not ask.
2. Digest comparison precedes revocation and expiry so that only the holder of
   a real key can ever observe those two outcomes.
3. Revocation and expiry precede scope so that an operator debugging a dead
   credential sees the death, not a scope complaint.

## State

A record carries the tenant, env, id, digest, the pepper version the digest
was derived under, scopes, an optional expiry, an optional grace deadline, and
a revoked flag.

`PepperVersion` is what makes pepper rotation a non-event: verification
recomputes with *that* version. A version absent from the ring is a distinct
outcome (`PepperGone`), because it is an operator error rather than a
credential error.

Revocation leaves the record in the index with its flag set, so the answer is
`Revoked` and not `NotFound`, and bumps the owning tenant's epoch.

## Caching and epochs

`Lookup` may serve a record from an in-process cache. A cached record is only
trustworthy while the tenant epoch it was read under is still the tenant's
current epoch. The verifier compares the two before using a cached record;
otherwise a revoke would be invisible to the process that performed it, which
`docs/rotation.md` §4.6 rules out.

## Scopes

A scope is a colon separated path. Grants match needs segment by segment.
There is exactly one wildcard form: a trailing `*`, honoured only when the
tenant configuration registers the wildcard string. An unregistered trailing
`*` is literal and matches nothing real. Needs are never wildcards.

## Audit

Each verify call appends one structured line: tenant when known, env, id,
reason code, request id, timestamp. The line does not contain the secret, the
presented string, the digest or pepper material. Reason codes come from the
fixed enumeration in `docs/audit.md` §5.4.

## Issuance

`mint.Mint` rejects an unknown env and a grace window outside `[0, 7d]`. It
derives the digest with the active pepper and records that pepper's version.
Grace of zero means no grace. Expiry of zero means no expiry.

Issuance is deliberately outside the `internal/verify` pipeline: a key that
cannot be minted correctly (bad env, oversized grace) fails at the control
plane, not at the gateway, and never produces a record that verification would
later have to explain away.

## Failure modes and what they are for

Each reason code answers a different question:

| code          | question                                                      |
|---------------|---------------------------------------------------------------|
| `Malformed`   | did the caller send something that is not a key at all?        |
| `NotFound`    | is there no such key (or the wrong secret for an existing id)? |
| `Revoked`     | was this key deliberately killed?                              |
| `Expired`     | has its lifetime (or rotation grace) run out?                  |
| `ScopeDenied` | is this live key simply not allowed to do that?                |
| `PepperGone`  | is the server missing pepper material for this record?         |

The first two are indistinguishable to a client; the middle three are
indistinguishable to a client too, but distinct in the audit trail and the
control panel. The last one is an operator-facing alarm: it means records exist
that the running configuration cannot verify, and the fix is to restore pepper
material or re-mint, not to ask the caller to retry.

