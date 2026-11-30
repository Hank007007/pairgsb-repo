# Authorization Model

This document defines how proxyauth decides whether an incoming request is
allowed, and what identity the upstream gateway is told about. It is normative
for routing, denial lists and header handling. Token validation lives in
`tokens.md`; caching and policy reload live in `decisions.md`.

## §1 Terminology

- **Route** — one entry in the policy table. A route carries a `prefix`, an
  optional `method`, a set of required `scopes`, an `audience`, and an optional
  `deny` list.
- **Subject** — the `sub` claim of a validated token.
- **Identity headers** — the headers this service writes so the upstream knows
  who the caller is. Clients must never be able to set them.

## §2 Routing

### §2.1 Longest path-segment prefix

A request path is matched against route prefixes by **path segments**, not by
raw string prefix. A route prefix matches when it is a whole-segment prefix of
the request path. The segment boundary is the `/` character.

Consequences:

- Prefix `/v1/admin` matches `/v1/admin`, `/v1/admin/` and `/v1/admin/users`.
- Prefix `/v1/admin` does **not** match `/v1/adminx`, `/v1/administrator` or
  `/v1/admin2/users`.
- Among all matching routes, the one with the **greatest number of path
  segments** wins. Ties on segment count are only possible between routes whose
  prefixes are identical; §2.3 breaks those ties by method specificity.

A prefix of `/` matches every path and has one segment (the empty segment).

### §2.2 Trailing slashes

A trailing slash does not create a new segment for the purpose of prefix
comparison. `/v1/admin/` and `/v1/admin` are both matched by prefix
`/v1/admin`, and both are distinct from `/v1/adminx`.

### §2.3 Method specificity

A route may declare a concrete method (`GET`, `POST`, …) or the wildcard `*`.
When more than one route matches the same path with the same segment count, a
route whose method exactly equals the request method takes priority over a
route whose method is `*`. A concrete-method route that does not equal the
request method does not match at all.

### §2.4 Method normalisation

Request methods are compared case-insensitively and are upper-cased before
comparison. `get` and `GET` are the same method.

### §2.5 Path normalisation

The request path used for matching excludes the query string. The path is
compared after collapsing repeated `/` between segments; an empty path is
treated as `/`.

### §2.6 No route

If no route matches a request, the request is **denied**. An unmatched request
is never implicitly allowed.

## §3 Authorization within a route

### §3.1 Order of checks

For a matched route the checks are evaluated in this order:

1. Subject denial (§3.2).
2. Token validity (see `tokens.md`).
3. Audience (see `tokens.md` §1.3).
4. Scopes (see `tokens.md` §2).

### §3.2 Deny before allow

If the route's `deny` list contains the caller's `sub`, the request is denied
with **403**, regardless of the scopes the token carries or of any allow that
would otherwise succeed. The `deny` list is evaluated before the scope check.

### §3.3 Unknown subjects

A subject that is not denied and whose token satisfies §3.1 is allowed when it
carries the route's required scopes. There is no per-subject allow list beyond
the scope check.

## §4 Identity headers

### §4.1 Strip client-supplied identity headers

Before any decision is made, every header whose name is one of the identity
header names is removed from the inbound request. This is a prefix of the
gateway contract: the gateway trusts only the headers this service writes.

### §4.2 Written headers

On an allow, this service writes:

- `X-User-Id` — the token `sub`.
- `X-Scopes` — the granted scopes, space separated, sorted.
- `X-Route-Id` — the identifier of the matched route.
- `X-Audience` — the route audience that the token satisfied.

### §4.3 No identity headers on deny

On a deny or on a failure-closed response, no identity headers are written.

### §4.4 Header names are case-insensitive

Header names compare case-insensitively. `x-user-id`, `X-User-Id` and
`X-USER-ID` are the same header. Stripping and writing use this
case-insensitive view.

### §4.5 Single value per identity header

Each identity header carries exactly one value. If a client sends several
values for the same identity header, all of them are stripped (§4.1).

### §4.6 Upstream authorization timeout

When a decision must consult an upstream authorizer, the consult has a bounded
timeout. If the consult times out or fails, the request fails **closed**: the
response is **503**, and it is not treated as allowed.

## §5 Response codes

| Outcome | Status |
|---|---|
| Allowed | 200 |
| Missing or invalid token | 401 |
| Authenticated but not authorised (deny list, audience, scopes) | 403 |
| No matching route | 403 |
| Upstream authorizer timeout or error | 503 |
