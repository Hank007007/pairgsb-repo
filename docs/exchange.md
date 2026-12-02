# chainmint — Token Exchange Design Notes

chainmint is the internal token exchange service. It implements the
RFC 8693 token-exchange grant so that a calling service (the *actor*) can take
its own access token (the *subject token*) and receive a new access token that
is usable only against a named downstream service.

The threat we are defending against is **privilege amplification**: an actor
must never be able to obtain a downstream credential that is broader than what
the subject token already authorises, that is addressed to a service the
subject token was never meant for, or that hides how many parties have been
involved in the delegation.

Terminology used below:

* **subject token** — the access token presented in the exchange request.
* **issued token** — the access token returned by chainmint.
* **self audience** — the audience value that identifies chainmint itself.
* **actor** — the client performing this exchange hop.

---

## 1. Request shape

An exchange request carries:

| field | meaning |
|---|---|
| `subject_token` | opaque access token being exchanged |
| `requested_audience` | the downstream service the issued token must be scoped to |
| `requested_scopes` | the permissions the caller wants on the issued token |
| `actor_token` | optional separate credential for the actor |

A successful response carries the issued `access_token`, its absolute
`expires_in`, the effective `scope`, the `audience`, and — when the exchange is
part of a delegation — the `act` claim.

Every rejection is reported with a stable error code. Rejections are the
default: an exchange proceeds only when *every* check below passes.

---

## 2. Subject token validation

Before anything else the subject token must be introspected and shown to be
active. A token is active only when it is authentic, has not passed its own
`exp`, and has not been revoked.

The issued token's `aud` claim contains the requested downstream audience. It
also names the exchange service itself, so that an issued token may serve as
the subject token of a further hop in a delegation chain.

---

## 3. Scope semantics

Scope tokens are space separated on the wire and colon separated internally.
Two shapes are recognised:

* `<service>:<action>` — coarse, e.g. `db:read`
* `<service>:<action>:<resource>` — resource level, e.g. `db:read:orders`

Normalisation strips surrounding whitespace and collapses duplicates while
preserving order. Comparisons in the checks below are exact after
normalisation.

---

## 4. Audience rules

### 4.1 Self audience

The subject token must itself be addressed to chainmint. Concretely, the
subject token's `aud` claim must contain the configured self audience. A token
issued for some other service is not a valid subject token for this exchange,
regardless of what the request asks for. `aud` may be a bare string or a list;
both forms are treated equivalently.

### 4.2 Requested audience

The requested audience must satisfy **both** of the following:

1. It is permitted by the service configuration (`allowed_audiences`).
2. It appears in the subject token's own `aud` claim.

These are independent obligations. A configuration that allows `svc-b` does not
by itself make an exchange to `svc-b` legal — the subject token must also have
been issued for `svc-b`.

### 4.3 Wildcard patterns

Configured audience entries may be exact, or may use a trailing `.*` to cover
one label of a two-label service name (for example `svc-b.*` covers `svc-b.api`
and `svc-b.worker`). A wildcard must not match the bare prefix, must not match
across more than one label, and must not be widened by case differences or by
surrounding whitespace. Audience comparison is exact and case-sensitive after
whitespace trimming.

---

## 5. Scope degradation

### 5.1 Subset rule

The effective scope of the issued token must be a subset of the subject
token's scope. It is never sufficient for a requested scope merely to be
"present somewhere"; the requested set must be covered by the granted set. If
any single requested scope is not covered, the request is rejected — the
service does not silently drop it and does not fall back to a union.

When the request asks for no scopes, the issued token carries the subject
token's scope unless a stricter policy is configured.

### 5.2 Resource-level scopes

For a three-segment scope `<service>:<action>:<resource>`:

* It is covered only by an identical scope, or by a broader grant that
  explicitly spans it (for example a grant of `<service>:<action>` may cover a
  specific resource under it where policy permits).
* A grant for one resource never covers a request for a *different* resource.
  Holding `db:read:orders` does not permit `db:read:users`.
* A two-segment request is not covered by a three-segment grant of the same
  service and action unless policy explicitly allows it.

---

## 6. Delegation chain

### 6.1 `act` claim

The issued token's `act` claim records who performed this hop. It is a JSON
object with at least `sub` (the actor) and, where available, `iss`.

### 6.2 Depth accounting

`max_chain_depth` bounds the number of delegation hops. The depth of a chain is
the number of nested `act` objects. A request whose subject token already
carries a chain at the limit is rejected before any token is minted.

### 6.3 Nesting

The chain is cumulative. When the subject token already carries an `act`
claim, the new hop is recorded by **nesting** the previous claim beneath the
new one — the previous `act` object becomes the `act` field of the new node.
A later hop must never replace or discard the earlier history. As a result, a
second hop produces a two-level `act`, a third hop a three-level `act`, and so
on, and depth accounting sees the full history rather than only the most
recent hop.

---

## 7. Introspection caching

### 7.1 Cache lifetime

Introspection results may be cached to avoid repeated verification, but a
cached entry is authoritative only while *both* of these hold:

1. the configured cache TTL has not elapsed since the entry was stored, and
2. the token is still within its own `exp`.

The entry lifetime is therefore the minimum of the TTL and the token's
remaining validity. An expired token must never be served from cache as active.

### 7.2 Revocation

Revocation is not something a TTL can express. Any token recorded as revoked
must be treated as inactive immediately, including within the cache window.
The cache must not return a stale `active` result for a revoked token. Cached
entries keyed to a token should be removed or bypassed when that token's
revocation state changes.

### 7.3 Negative results

Inactive introspection results are not cached as reusable positives. Only
results that are active at the time of caching may be reused, and only under
the lifetime rules above.

---

## 8. Errors

| code | when |
|---|---|
| `invalid_token` | subject token missing, forged, expired, revoked or otherwise inactive |
| `invalid_audience` | self-audience or requested-audience rules fail |
| `invalid_scope` | requested scope is not a subset of the subject token's scope |
| `chain_too_deep` | delegation chain is at `max_chain_depth` |

---

## 9. Out of scope

chainmint does not perform user consent, refresh-token issuance, or
cross-domain federation. It trusts the configured `allowed_audiences`; it does
not discover downstream services dynamically.
