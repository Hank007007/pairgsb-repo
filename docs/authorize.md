# Authorization endpoint

The authorization endpoint (`GET/POST /authorize`) is the first leg of the
authorization-code flow. It runs behind the login middleware and in front of
the authorization-code store. It is responsible for four things, in order:

1. identifying and validating the client,
2. validating the redirect URI against the client registration,
3. validating the requested scope against the client registration, and
4. deciding whether the request can be granted, must render consent, or must
   send the user back through login.

This document states the required behaviour. It deliberately does not
prescribe code.

## 1. Request shape

The endpoint accepts these parameters:

| parameter | required | meaning |
|---|---|---|
| `client_id` | yes | identifier of the registered client |
| `redirect_uri` | yes | absolute URI the response is delivered to |
| `response_type` | yes | must be `code` |
| `scope` | no | space-delimited scope list |
| `state` | no | opaque value returned unchanged on success |
| `code_challenge` | conditional | PKCE challenge (see `pkce.md`) |
| `code_challenge_method` | conditional | PKCE method (see `pkce.md`) |
| `prompt` | no | `none`, `login`, `consent` (space-delimited) |
| `max_age` | no | maximum age, in seconds, of the user's authentication |

A request with an unknown `client_id` is rejected locally: the response is an
error page served from this site (HTTP 400) and the request is never
redirected anywhere.

## 2. Redirect URI validation

### 2.1 Exact match after RFC 3986 normalization

The `redirect_uri` in the request is compared with each redirect URI
registered for the client **after RFC 3986 normalization of both sides**.
Normalization is applied to the scheme, host and path (for example,
lower-casing the scheme and host, removing dot segments such as `..`, and
expanding percent-encoding where the standard requires). The comparison is
then **full-string equality**.

The following are therefore *not* equivalent and must not match:

- `https://app.example.com/cb` and `https://app.example.com/cb/`
  (a trailing slash is part of the path),
- `https://app.example.com/cb/../admin` and `https://app.example.com/admin`
  unless the registered URI normalizes to the latter,
- `https://app.example.com/cb?x=1` and `https://app.example.com/cb`
  unless the query is part of the registration.

Registered redirect URIs may contain wildcard patterns. A wildcard is only
permitted to stand for a path segment, or a run of path segments, **up to but
not including** any query string or fragment. A wildcard must never consume
or be satisfied by the query string, the fragment, or the authority. Matching
that relies on string prefixes that are not bounded by path-segment
boundaries is not a valid interpretation of a wildcard.

### 2.3 Redirect URI mismatches stay local

When the request's `redirect_uri` does not match the registration, the
endpoint **must not** redirect the user agent. Redirecting to a URI that has
not been validated would deliver the error (and any user-visible state) to an
arbitrary destination. Instead the endpoint responds with an error page
served from this site (HTTP 400). The untrusted URI is never used as a
`Location` value, not even with an `error` parameter appended.

### 3.2 Requested scope must be a subset of the registration

Every requested scope must appear in the client's registered scope list. If
**any** requested scope is not registered, the request is rejected as a whole:
no authorization code is minted and no partial grant is issued. The endpoint
must not silently intersect the request with the registration and continue
with whatever is left.

Scope strings are space-delimited. Order is preserved and duplicates are
dropped; the granted scope set is the requested set when it passes the subset
check.

### 3.5 `state` is echoed verbatim

On every successful completion of the flow (an immediate grant or a grant
after consent), the `state` value from the request is reproduced unchanged as
the `state` query parameter of the redirect. It is also echoed on errors that
are safely returned to a validated redirect URI. Omitting it, encoding it
again, or dropping it on any success branch is not acceptable.

## 4. Decision order

The endpoint evaluates, in this order:

1. client exists,
2. redirect URI matches (failure → local error page),
3. requested scope is a subset of registration (failure → error to the
   validated redirect URI),
4. PKCE is acceptable for this client type (failure → error to the validated
   redirect URI),
5. a login session exists (absent → send to login),
6. re-authentication is required by `prompt`/`max_age`
   (see `consent.md`),
7. consent is required (see `consent.md`),
8. issue the authorization code.

An error in an early step stops evaluation; later steps do not run.
