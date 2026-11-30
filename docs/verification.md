# Verification

`Verify` is the only entry point the gateway uses. It takes the bytes the
client presented and returns a decision: either an identity (tenant, env, id,
scopes) or a reason code drawn from the fixed set in `docs/audit.md` §5.4.

## 3.1 Order of checks

The checks run in this order and the first failure wins:

1. **parse** — split the presented string into prefix, env, id and secret.
2. **shape** — every field matches `docs/key-format.md` §2.1.
3. **index lookup** — find the record for the id.
4. **digest comparison** — recompute the digest from the presented secret and
   the pepper version *recorded on the record* and compare it with the stored
   digest.
5. **revocation** — is the key revoked as of "now"?
6. **expiry** — is the key past its `expiresAt`, and, for a key that is inside
   a rotation grace window, is that window over?
7. **scope** — does the record grant every scope the caller needs?

The order is not cosmetic. Checks 5–7 all look at the same record, but a key
that has been revoked must be reported as revoked even when the client also
asked for a scope it does not hold; an integration operator chasing a 403
needs to know that the key is dead, not that it lacks a scope. Equally, a key
that fails the digest comparison must not be distinguishable from a key that
does not exist (see §3.3), so digest comparison has to come before the checks
that can only be reached by the true holder of the key.

A key that passes every check yields an identity and an `allow` audit line.

## 3.2 Reason codes

The verifier reports exactly one of:

| code          | meaning                                                      |
|---------------|--------------------------------------------------------------|
| `Malformed`   | the presented string does not have the shape of a key        |
| `NotFound`    | no record exists for the id presented                        |
| `Revoked`     | the record exists but has been revoked                       |
| `Expired`     | the record exists but is past its expiry or grace window     |
| `ScopeDenied` | the record is live but does not grant a required scope       |
| `PepperGone`  | the record is live but its pepper version is no longer held  |
| `allow`       | the key is live and holds every required scope               |

`PepperGone` is the outcome when a record references a pepper version that is
not present in the current pepper ring. It is a server-side configuration
problem, not a credential problem, and it must not be reported as if the
client had presented the wrong secret.

## 3.3 Existence disclosure

`Revoked` and `Expired` are distinct reason codes *for operators*. They are
not for clients. The gateway maps both, and `NotFound`, to the same HTTP 401
body. The distinction exists so the audit trail and the control panel can tell
an operator "this key was revoked when the secret leaked" from "this key was
never issued", while an attacker holding a random string learns nothing.

For the same reason the digest comparison happens before the revocation and
expiry checks, and the revocation/expiry checks happen before the scope check:
the only party that can reach `ScopeDenied` is the party that holds a live,
unrevoked, unexpired key.

`Malformed` may also be mapped to 401. It must never be mapped to 400 with a
body that echoes the presented string — the presented string is a credential.

## 3.4 Digest comparison

The stored value is an HMAC digest keyed with a pepper. Verification
recomputes the digest with the same pepper version the record was minted
under, not with whatever pepper happens to be active now. The pepper ring is
append-only in time but versions can be retired; a retired version means the
records minted under it can no longer be verified (see `PepperGone`).

## 3.5 Scopes

A scope is a `:`-separated path, for example `read:orders` or
`write:invoices:line`.

- Matching is **segment by segment and exact**. `read:orders` does not grant
  `read:orders:admin`: the grant has two segments, the need has three.
- No implicit prefix matching. `read` does not grant `read:orders`.
- The only wildcard is a trailing `*`, and only when the wildcard string is
  registered for the tenant in the configuration. `read:orders:*` written down
  by a caller in a request is meaningless; wildcards live in the *granted*
  set, never in the *needed* set. A registered grant ending in `*` covers the
  scope obtained by deleting the `*` itself as well as everything below it, so
  `read:orders:*` covers both `read:orders` and `read:orders:admin`.
- An unregistered wildcard is treated as an ordinary segment and matches the
  literal string `*`, which no real scope contains. In other words, a grant of
  `read:orders:*` is inert unless the configuration lists it.
- The needed set is closed: a request that needs several scopes is allowed
  only if every needed scope is granted.

## 3.6 Env

The env of the presented key must equal the env of the record. A key whose id
exists in a different env is, for this env, `NotFound` — the index is keyed by
env and id together.

## 3.7 Timing

Digest comparison is length-constant and data-independent in the bytes that
differ. The verifier compares digests of equal length; it never returns early
on the first differing byte, and it never compares the presented secret to
anything. Both digests are derived values, and a wrong secret of the right
shape costs the same as a wrong secret of the wrong shape at this stage.

## 3.8 Caching

The verifier may consult an in-process cache of index records. The cache is
advisory: a record observed as revoked must not be served again even if its
non-revoked copy is still cached. Revocation bumps the tenant epoch
(`docs/rotation.md` §4.6) and the verifier checks the epoch of the cached
record against the current epoch before trusting it.
