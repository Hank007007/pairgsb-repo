# actchain exchange profile

This document defines the platform profile of OAuth 2.0 Token Exchange
(RFC 8693) as implemented by `actchain`. It states the required behaviour of
the exchange endpoint. It does not prescribe code structure.

Requests are JSON objects with the parameters below. A field named
`requested_*` is a request from the caller, never an entitlement.

| parameter | required | meaning |
|---|---|---|
| `subject_token` | yes | the caller's own credential being exchanged |
| `subject_token_type` | no | defaults to the access-token type URI |
| `actor_token` | no | credential of the principal on whose behalf the call is made |
| `requested_scope` | no | space-delimited string or array of scopes |
| `audience` | no | target audience, string or array |
| `requested_ttl` | no | requested lifetime in seconds |

## 1. Endpoint

### 1.1 Client identity

The caller is identified by the `client_id` argument of
`ExchangeService.exchange`, not by anything inside the request body. Every
known client has exactly one delegation policy (see
`delegation-policy.md`).

### 1.2 Response

A successful exchange returns:

- `access_token`: the newly signed token
- `issued_token_type`: `urn:ietf:params:oauth:token-type:access_token`
- `token_type`: `Bearer`
- `expires_in`: seconds until the new token expires
- `scope`: the granted scopes
- `audience`: the granted audiences
- `audit`: a record describing the decision

The new token's `iss` is always the exchange service itself. Its `sub` is the
subject token's `sub`. Its `jti` is fresh for every issuance.

## 2. Presented token validation

Both the subject token and, when present, the actor token are validated by
the same rules before anything is issued.

### 2.1 Integrity and lifetime

The signature must verify against the key for the token's `kid`. The token
must not be expired at the time of the exchange.

### 2.2 Token type

`subject_token` must be an access token. The token type is carried in the
token's `typ` claim, which must be `access_token`. Identity tokens
(`typ` of `id_token`), refresh tokens (`typ` of `refresh_token`), and any
other type are rejected. An `actor_token`, when supplied, is subject to the
same type requirement.

### 2.3 Issuer and audience

The token's `iss` must be one of the issuers the exchange service trusts,
and additionally it must be an issuer the calling client is permitted to
proxy under its delegation policy.

The token's `aud` must contain the exchange service identifier. `aud` may be
a single string or an array of strings; membership is exact. A value that
merely contains the service identifier as a substring is not an audience
match.

### 2.4 Claims handed to issuance

Validation yields the token's claims, not merely a pass/fail result. Issuance
depends on the subject token's `exp`, `scope`, and existing `act` claim, and
on the actor token's `scope` and existing `act` claim.

## 3. Scope

### 3.1 Subject narrowing

The granted scope is the set intersection of the requested scope and the
subject token's scope. A scope asked for but not held by the subject is not
granted. The granted scope, not the requested scope, appears in the issued
token.

### 3.2 Policy narrowing

The granted scope is also confined to the scopes the client's delegation
policy permits. A request outside the policy allowance is narrowed to the
permitted portion.

### 3.3 Actor narrowing

When an actor token is present, the granted scope is further intersected with
the actor token's scope. The final scope is therefore the intersection of
request, subject, policy allowance, and actor.

### 3.4 Empty results

The endpoint may issue a token with an empty scope only when the caller
asked for no scope. If the caller asked for scope and every requested scope
was removed, the request is rejected.

## 4. Delegation chain

### 4.1 `act` claim

When an actor participates, the issued token carries an `act` claim whose
`sub` is the actor's subject. The claim forms a chain: each node may itself
carry an `act` claim identifying the principal that delegated to it.

### 4.2 Preservation of the actor's chain

The actor token's own `act` claim is carried into the issued token unchanged
and nested beneath the actor's entry. The chain therefore reflects the full
delegation history rather than only the innermost actor. Ordering is
outermost-first: the new actor is at the top, and the actor's existing chain
follows beneath it.

### 4.3 Depth limit

The resulting chain may contain at most three entries. A request whose
combined chain would exceed three entries is rejected.

## 5. Lifetime

### 5.1 Expiry

The issued token's `exp` is the earliest of:

- the exchange time plus the requested TTL,
- the subject token's `exp`,
- the exchange time plus the client policy's `max_ttl`.

An issued token never outlives the credential it was derived from, and never
outlives the policy ceiling. `iat` and `nbf` are the exchange time and
`expires_in` reports the resulting remaining lifetime.

## 6. Audience

### 6.1 Intersection with policy

The issued token's `aud` is the intersection of the requested audience and
the client policy's allowed audiences. When the request omits an audience,
the policy's allowed audiences are used. An empty intersection is rejected;
the service does not issue a token with no audience.

### 6.2 Representation

A single-element audience is emitted as a JSON array with one element.

## 7. Replay and caching

### 7.1 Replay identifiers

Every presented subject token has a `jti`. A given `jti` may be exchanged
successfully at most once. A second presentation of the same `jti` is
rejected, whether it arrives sequentially or concurrently.

### 7.2 Atomicity

The replay check and the recording of the identifier form one atomic
operation. Two concurrent requests bearing the same `jti` must not both
succeed.

### 7.3 Result caching

The service may cache exchange results within the process. A cache entry is
valid only for the exact inputs that produced it: the subject token, the
actor token, the requested scope, the requested audience, the requested TTL,
and the current delegation policy version. A change to any of these must
produce a fresh result rather than a reuse of an earlier one. Reloading the
policy table invalidates earlier cached results.
