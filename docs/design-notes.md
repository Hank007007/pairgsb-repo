# proxyauth — Design Notes

This note describes what proxyauth is meant to do and why the pieces are
shaped the way they are. The normative rules live in `docs/authz-model.md`,
`docs/tokens.md` and `docs/decisions.md`; this file is the narrative.

## Position in the request path

proxyauth is an ext_authz sidecar. The gateway calls it once per request; it
answers allow or deny. On allow the gateway forwards the request upstream using
the headers this service returns. The gateway does not re-validate anything, so
the identity headers this service writes are authoritative and the request's
own copies must never leak upstream.

## Request flow

```
inbound request
  → strip identity headers (case-insensitive)
  → route match (path segments, method specificity)
  → token verification (algorithm, key, signature, claims)
  → authorization (deny list, audience, scopes)
  → decision cache lookup / store
  → allow: write identity headers; deny: 403; invalid token: 401
  → upstream consult timeout: 503
```

The order matters. Stripping happens before anything else so no later branch
can accidentally forward a client header. Route matching happens before token
verification so that a request with no route is denied without spending work on
its token.

## Route matching

Prefixes are compared as whole path segments: a prefix matches when the request
path equals it or continues with `/`. Longest-segment prefix wins, which gives
the usual most-specific-route behaviour. Two routes can share a prefix; then a
concrete method entry wins over the `*` entry, and a concrete entry only matches
its own method. `compileRoute` records the segment count and boundary so the
matcher does not re-derive them per request.

## Token verification

The key set is a `kid → PEM` map. The token's `kid` selects the key; there is no
implicit default. The declared algorithm selects how the signature is checked,
but only RS256 and ES256 are in the allow-list — the algorithm is not free-form
input. After the signature, the claim checks run: `sub` present, `exp`/`nbf`
within the skew window, `aud` containing the route audience exactly, and every
required scope present verbatim, where the scope string is space separated.

## Decisions and caching

The expensive path is the upstream authorizer. Results are cached under a key
covering subject, scope-set hash, route, method and policy version, so a
different scope set or method can never reuse another decision. Deny results
expire quickly (10 s) because they may reflect a transient upstream state;
allow results live longer (60 s). Reloading policy bumps the version, which
moves every key and makes old entries unreachable — that is the invalidation
mechanism, not pointer clearing.

## Failure posture

Everything fails closed. No route is a deny. A token that does not verify is a
401. An upstream consult that times out or errors is a 503. Only a fully
validated, authorised request produces identity headers.

## Non-goals

- No signing keys are generated here; keys come from `testdata/keys` and the
  policy file names them by `kid`.
- Only standard-library crypto is used.
