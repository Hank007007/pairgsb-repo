# Routing specification

This document defines how `routelathe` resolves an incoming request to a
registered route. It describes observable behaviour only: what a route is, how
path patterns are interpreted, how hosts are compared, how registration is
validated, and how competing matches are ordered. It intentionally says nothing
about module layout or algorithms.

## 1. Scope

A `routelathe` instance holds a set of routes. Each route is registered by a
tenant through the control plane and binds:

- a **tenant** identifier,
- a **host pattern**,
- an HTTP **method**,
- a **path pattern**,
- a **handler**.

An incoming request carries a host header value, a method, and a request path.
Routing produces at most one handler and the parameters captured from the path.

## 2. Route model

A route registration has the following logical fields:

| Field | Meaning |
|---|---|
| `tenant` | Opaque tenant identifier. |
| `host` | Host pattern; see §5. |
| `method` | HTTP method, compared case-insensitively. |
| `pattern` | Path pattern; see §3. |
| `handler` | Callable selected when the route matches. |

The router assigns every registration a distinct route identity. Two
registrations are distinct routes even when their host pattern, method, and
path pattern are identical; each keeps the handler supplied at registration
time.

A successful match reports the selected handler, the decoded path parameters,
and the route record that was selected.

## 3. Path pattern grammar

### 3.1 Segments, special tokens, and literals

A path pattern is a string beginning with `/`, split into segments on `/`.

Exactly two token forms carry special meaning, and only when the token occupies
a whole segment:

- `:name` — a **parameter**, where `name` matches
  `[A-Za-z_][A-Za-z0-9_]*`.
- `*name` — a **wildcard**, where `name` matches
  `[A-Za-z_][A-Za-z0-9_]*`.

Every other character in a pattern is **literal**. This includes regular
expression metacharacters such as `(`, `)`, `[`, `]`, `{`, `}`, `|`, `+`, `*`,
`?`, `.`, `^`, `$`, and `\`, as well as `%`. A literal segment matches exactly
the characters it contains; it does not match a different string that happens to
resemble a regular expression built from those characters.

A segment that merely contains `:` or `*` is not a parameter or wildcard. A
segment that starts with `:` or `*` but whose remainder is not a valid `name`
is not a valid token and makes the pattern structurally invalid (§3.3).

### 3.2 Parameter and wildcard matching

- A parameter matches exactly one non-empty path segment. It never consumes a
  `/`, so it captures no more than one segment.
- A wildcard matches the remaining path, which is zero or more segments. It is
  only legal as the final segment of a pattern.
- A pattern may contain at most one wildcard.
- A parameter or wildcard name may appear only once per pattern.

### 3.3 Structural validity

A pattern is structurally valid when all of the following hold:

1. It is a non-empty string.
2. It begins with `/`.
3. It contains no `?` or `#` character.
4. It contains no empty interior segment (a trailing slash is permitted).
5. Every segment beginning with `:` is a well-formed parameter token.
6. Every segment beginning with `*` is a well-formed wildcard token, and that
   segment is the final segment.
7. At most one segment is a wildcard.
8. No parameter or wildcard name is repeated.

Literal content is never rejected for resembling a regular expression. A
pattern such as `/v1/(a+)+` or `/reports/x|y` is valid and the punctuation is
matched literally.

## 4. Path decoding

### 4.1 Decoding rules

Path parameters are extracted from the request path and then decoded exactly
once with percent-decoding semantics (`decodeURIComponent` or equivalent).

- Decoding is applied one time to each captured segment. A percent escape that
  produces another percent escape is not decoded again; for example the input
  `%252e%252e` decodes to `%2e%2e`, not to `..`.
- A malformed percent escape makes the request path invalid for all routes; it
  must not produce a match.
- After decoding a segment, a segment whose value is exactly `.` or exactly
  `..` makes the request path invalid for all routes; it must not produce a
  match.
- An invalid request path does not fall through to a less specific route.

### 4.2 Wildcard values

A wildcard captures the remaining path. The captured text is split on `/` into
segments; each segment is decoded exactly once and subjected to the same `.`
and `..` rejection as an ordinary parameter. The wildcard parameter value is
the decoded segments joined with `/`. Empty trailing segments are preserved as
empty strings.

## 5. Host matching

### 5.1 Host pattern forms

A host pattern is one of:

- an exact host, such as `example.com`;
- a subdomain wildcard, such as `*.example.com`;
- the catch-all `*`.

### 5.2 Normalisation and label boundaries

Before comparison, both the request host and the host pattern are normalised:

- comparison is case-insensitive;
- a trailing port is removed from the request host, including `host:8443` and
  bracketed IPv6 forms such as `[::1]:8443`;
- surrounding whitespace is removed.

Comparisons respect label boundaries:

A host pattern without a wildcard matches exactly the normalised request host.
It does not match a longer host that merely ends with the same text. In
particular `example.com` matches `example.com` but not `evil-example.com` and
not `api.example.com`.

A host pattern beginning with `*.` matches any normalised host that ends with
`.` followed by the remainder of the pattern, with at least one label in front
of that boundary. Thus `*.example.com` matches `api.example.com` and
`a.b.example.com`, but not `example.com` and not `evil-example.com`.

A host pattern consisting of exactly `*` matches any host.

## 6. Registration and validation

### 6.1 Validation applies everywhere

Every registration is checked against §3.3 before it can become routable. The
check is part of registration semantics, not a development aid: it applies in
every environment, including production. A structurally invalid pattern is
rejected at registration time and no part of it becomes reachable at request
time.

A rejected registration does not consume a route identity and does not alter
previously registered routes.

### 6.2 Compilation failures

A structurally valid pattern always compiles. A registration whose pattern
cannot be compiled is rejected as invalid rather than leaving a partially
registered route.

## 7. Dispatch

### 7.1 Compiled-pattern cache and isolation

Compiling a path pattern is an internal optimisation. A compiled pattern and the
handler selected for a route may be reused only by routes that share the same
tenant, the same host pattern, the same method, and the same path pattern.

Routes that differ in any of those fields are independent. In particular, two
tenants that register the same path pattern under different host patterns must
not share a compiled entry, and a request must never be answered with a handler
registered by a different route.

### 7.2 Match ordering

Among routes that accept the request method and whose host pattern matches the
request host, the router selects the most specific path match. Specificity is
compared segment by segment from left to right:

1. a literal (static) segment is more specific than a parameter;
2. a parameter is more specific than a wildcard;
3. the first segment at which two candidates differ decides the order;
4. if one candidate runs out of segments first, the candidate with a wildcard
   at that position is least specific;
5. if candidates have identical specificity, the earlier registration wins.

Registration order alone never lets a parameter route or wildcard route win over
a static route for the same path.

### 7.3 Match result

A match produces:

- the selected route's `handler`,
- an object mapping parameter and wildcard names to decoded string values,
- the selected route record, including its tenant, host pattern, method, and
  path pattern.

When no route matches, dispatch produces no handler. A request path that is
invalid under §4 produces no handler even if some route's pattern would
otherwise be structurally compatible.

## 8. Conformance examples

| Host pattern | Request host | Match |
|---|---|---|
| `example.com` | `example.com` | yes |
| `example.com` | `EXAMPLE.com:8443` | yes |
| `example.com` | `evil-example.com` | no |
| `example.com` | `api.example.com` | no |
| `*.example.com` | `api.example.com` | yes |
| `*.example.com` | `example.com` | no |

| Path pattern | Request path | Result |
|---|---|---|
| `/users/:id` | `/users/42` | `id = "42"` |
| `/users/:id` | `/users/42/posts` | no match |
| `/assets/*rest` | `/assets/css/app.css` | `rest = "css/app.css"` |
| `/v1/(a+)+` | `/v1/(a+)+` | match, literal |
| `/v1/(a+)+` | `/v1/aaaa` | no match |
| `/reports/x\|y` | `/reports/x\|y` | match, literal |
| `/files/:name` | `/files/%252e%252e` | `name = "%2e%2e"` |
| `/files/:name` | `/files/%2e%2e` | no match (decodes to `..`) |

| Registered first | Registered second | Request path | Selected |
|---|---|---|---|
| `/users/:id` | `/users/me` | `/users/me` | `/users/me` |
| `/files/*rest` | `/files/:name` | `/files/readme` | `/files/:name` |
