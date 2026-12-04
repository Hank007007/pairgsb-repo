# Design notes

This note describes how `actchain` is put together and what each part is
responsible for. It is a design reference, not an implementation guide:
where it states a rule, the normative wording lives in
[`exchange-profile.md`](exchange-profile.md) or
[`delegation-policy.md`](delegation-policy.md).

## 1. Shape of a request

An exchange is a trusted caller (`client_id`) submitting a JSON body with a
subject token, an optional actor token, and requested scope, audience, and
TTL. The service produces a new signed token or raises an error from
`exchangectl.errors`. The external entry point is
`ExchangeService.exchange(client_id, payload)`.

## 2. Components

- **`request`** — turns the wire body into a typed request. Scope and
  audience accept both the space-delimited string form and the array form.
  It does not interpret policy or inspect tokens.
- **`verify`** — decides whether a presented token is acceptable to the
  service: integrity, lifetime, type, issuer trust, and audience. The result
  of verification is the token's claims, which later stages need.
- **`scope`** — pure functions for parsing, formatting, and intersecting
  scope sets. Narrowing is a set operation and has no I/O.
- **`policy`** — the per-client delegation policy table and its version.
  Policies are immutable value objects; reloading builds a new table and
  advances the version.
- **`issue`** — assembles the claims of the new token from the decided
  scope, audience, and lifetime, and signs it. It decides nothing about
  policy; it renders decisions that earlier stages made.
- **`service`** — orchestrates: parse, look up policy, verify both tokens,
  narrow scope and audience, bound lifetime, check replay, issue, and cache.
- **`store`** — bookkeeping for replay identifiers and expiry.
- **`jwtutil` / `keyring`** — compact JWS (HS256) encoding and the static
  key table. Tokens are compact JWS with `alg` and `kid` in the header.

## 3. Order of decisions

A request is processed in this order, and later stages may only narrow what
earlier stages allowed:

1. parse and validate the request shape;
2. resolve the caller's policy;
3. verify the subject token and obtain its claims;
4. check the subject issuer against the policy;
5. verify the actor token, if present, and check the actor requirement;
6. narrow scope (request ∩ subject ∩ policy ∩ actor);
7. intersect audience with the policy allowance;
8. bound the lifetime by the request, the subject, and the policy ceiling;
9. check the replay identifier atomically;
10. assemble and sign;
11. record the audit entry and cache the result.

No stage widens a value produced by an earlier stage. In particular, the
scope and audience that are signed are the ones the narrowing stages
computed, and the audit record reports the same values.

## 4. Token contents

The issued token is an access token signed by the exchange service. Its
subject is carried over from the subject token. It carries a fresh `jti`.
When an actor participates it carries a complete `act` chain, outermost
actor first, preserving the actor's own delegation history. Its lifetime is
never longer than the credential it came from.

## 5. Delegation chain invariants

- The chain has one node per delegation hop observed by the service.
- An actor token's existing `act` claim is copied, not flattened.
- The chain is bounded in depth; a request that would exceed the bound is
  rejected rather than truncated.

## 6. Caching and idempotence

The service keeps an in-process result cache. A cached result is only
reusable for the exact decision inputs — subject, actor, requested scope,
requested audience, requested TTL, and the policy version under which the
decision was made. Replay protection is separate: a given subject `jti` is
consumed once, and the check-and-consume is atomic with respect to
concurrent callers.

## 7. Testing

The suite in `tests/` exercises the exchange through the public service
entry point. Token minting helpers in `tests/helpers.py` sign arbitrary
claims with the configured issuer keys, so tests can construct any presented
token they need. Tests are expected to cover the profile clauses above, not
only the happy path.
