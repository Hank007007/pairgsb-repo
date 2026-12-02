# authorize-spec — authorization endpoint contract

This document is normative for `GET /authorize`. It defines request handling
order, which errors are returned to the user agent directly and which are
returned to the client's redirect endpoint, and the rules for every request
parameter.

Clause identifiers are stable and may be cited in reviews and tests.

## §1 Terminology

- **Client** — the OAuth client identified by `client_id`.
- **Client redirect endpoint** — one of the URIs registered for the client.
- **Public client** — a client that cannot keep a secret (`token_endpoint_auth_method = none`).
- **Confidential client** — a client that authenticates at the token endpoint.
- **User agent** — the browser.
- **Session** — an authenticated user session established by the server.
- **Grant/consent record** — the record that a given user has approved a given
  client for a given set of scopes.

## §2 Request parameters

### §2.1 `client_id`

Required. Must identify a registered client. When it does not, the request is
processed under §3.2.

### §2.2 `redirect_uri`

Required. Its value must be compared against the client's registered redirect
URIs according to `docs/redirect-uri.md`. When it does not match, the request
is processed under §3.2.

### §2.3 `response_type`

Required. Must be evaluated under §4.

### §2.4 `state`

Optional. An opaque value supplied by the client. It is not validated beyond
transport encoding. Under §8.4 it must be returned unchanged.

### §2.5 `scope`

Optional. When absent, the client's registered default scopes are used.
Evaluated under §6.

### §2.6 `code_challenge` and `code_challenge_method`

Evaluated under §5.

### §2.7 `prompt`

Optional, space-delimited set. Recognized values are `none`, `login`, and
`consent`. Unknown values are ignored. Evaluated under §7.

### §2.8 `response_mode`

Not supported. The only response modes are the query-string redirect and the
JSON error response described in §3. Any other `response_mode` value is an
unsupported request and handled under §3.2 as `invalid_request`. The value is
checked only after the redirect target is trusted; an untrusted request is
rejected before it is looked at.

## §3 Error responses

### §3.1 Response forms

An error is represented in one of two forms:

- **JSON form** — HTTP 400 with `Content-Type: application/json` and a body

  ```json
  { "error": "invalid_request", "error_description": "..." }
  ```

- **Redirect form** — HTTP 302 to the client's redirect endpoint with `error`,
  optional `error_description`, and `state` in the query component.

### §3.2 Error routing

This clause decides which party receives an error. The answer depends on
whether the redirect target can be trusted.

**Untrusted target.** The following conditions mean the server cannot trust
the redirect target:

- `client_id` is missing or unknown;
- `redirect_uri` is missing, malformed, or does not match a registered URI for
  the client.

In these cases the server must:

1. NOT issue any redirect. In particular, it must not redirect to the
   `redirect_uri` supplied in the request, nor to any URI derived from it, nor
   to the authorization endpoint's own address with the error appended.
2. Respond with the JSON form of §3.1.
3. Keep the `error_description` generic. It must not reveal whether the client
   exists, which redirect URIs are registered, or which component of the
   comparison failed.

The user agent stays on the authorization server's page and receives the JSON
error.

**Trusted target.** Once both `client_id` and `redirect_uri` are trusted (a
registered client and a matching registered redirect URI), every later
validation error is returned to the client using the redirect form of §3.1.

- The redirect uses HTTP 302.
- `state` must be included whenever it was present in the request (§8.4).
- The redirect location must use exactly the `redirect_uri` value supplied in
  the request (which, by §2.2, equals a registered URI); no path or query
  rewriting is performed beyond adding the response parameters.
- No authorization code is issued.

No response after trust is established may use the JSON form, and no response
before trust is established may redirect.

### §3.3 Validation order

Errors are surfaced in this order. The first failing check decides the
response; later checks are not evaluated.

1. `client_id` and `redirect_uri` trust (§3.2).
2. `response_type` (§4).
3. PKCE (§5).
4. `scope` validity (§6).
5. `prompt` evaluation and consent (§7).

### §3.4 Error codes used by this endpoint

| error | meaning |
| --- | --- |
| `invalid_request` | malformed or unsupported request, including untrusted redirect target (§3.2) and an unsupported `response_type` (§4) |
| `unsupported_response_type` | reserved for a syntactically valid but unsupported response type |
| `invalid_scope` | requested scope is not registered for the client or is malformed (§6) |
| `login_required` | silent authentication cannot proceed because no session exists (§7.1) |
| `consent_required` | silent authorization cannot proceed because consent for the current scopes is missing or stale (§7.1) |
| `access_denied` | the user declined consent |
| `server_error` | internal failure |

### §3.5 Error description hygiene

`error_description` values that reach the browser as JSON must be short and
generic. They must not echo the submitted `redirect_uri`, the list of
registered URIs, or the existence of a client.

## §4 `response_type`

### §4.1 Only `code`

The only supported response type is the exact, single value `code`.

- A request whose `response_type` is not exactly `code` must be rejected with
  `invalid_request`. This includes compound values such as `code token`,
  `token`, `code,code`, an empty value, or `CODE`.
- Values are compared as an exact string; a value that merely contains `code`
  as a substring is not acceptable.

### §4.2 Response

On success the authorization response is a redirect to the client redirect
endpoint carrying at least `code` and, when supplied, `state`.

## §5 PKCE

### §5.1 Challenge syntax

`code_challenge` must be the base64url encoding of the SHA-256 digest of the
`code_verifier`, without padding. It must be 43 characters long, using the
base64url alphabet `A-Z a-z 0-9 - _` and no `=`. A challenge that fails this
syntax check is `invalid_request`.

### §5.2 Method

The authorization server supports exactly one challenge method: `S256`.

- `code_challenge_method` must be exactly `S256`.
- `plain` is rejected with `invalid_request`.
- An omitted method is not treated as `plain` and is not accepted: the method
  must be stated explicitly.
- Any value other than `S256` is `invalid_request`.

### §5.3 Requirement

- **Public clients** MUST supply PKCE on every authorization request: both
  `code_challenge` and `code_challenge_method=S256`. A public client request
  without `code_challenge` is rejected with `invalid_request`. A public client
  request whose method is `plain`, absent, or anything other than `S256` is
  rejected with `invalid_request`.
- **Confidential clients** MAY use PKCE. When they do, §5.2 and §5.1 apply in
  full.

The requirement is not conditional on the request happening to include a
challenge. The server determines the client type from its registration and
enforces the rule for that type.

### §5.4 Binding to the code

The `code_challenge` and the method are bound to the issued code. The token
endpoint re-checks them under `docs/token-spec.md`.

## §6 `scope`

### §6.1 Space-delimited tokens

`scope` is a space-delimited list of scope tokens. Duplicate tokens are
collapsed. Empty tokens are ignored.

### §6.2 Scope validity and `offline_access`

Every requested scope token must be present in the client's registered scope
set. If any token is not registered, the request is rejected with
`invalid_scope`, returned per §3.2 (that is, to the redirect endpoint, because
the redirect target is by then already trusted).

When `scope` is absent, the request uses the client's registered default
scopes; defaults are always a subset of the registered set.

`offline_access` is handled separately from ordinary scopes:

- It must be explicitly requested; it is never part of a default scope set and
  never implied.
- It is only honored when the client is registered with
  `offline_access_allowed = true`.
- When a client is not allowed to use it, a request that includes
  `offline_access` is rejected with `invalid_scope`.
- When honored, `offline_access` is included in the consent record and in the
  scopes bound to the code, and it is the only scope that can yield a refresh
  token at the token endpoint.

### §6.3 Scope is part of consent

The set of granted scopes is part of what the user consents to. §7.3 defines
when a scope change requires a new consent.

## §7 Consent and `prompt`

### §7.1 `prompt=none`

`prompt=none` is a request for silent processing. The server must never render
a consent page (or any interactive page) in this mode.

- If there is no active session for the user agent, respond per §3.2 with
  `login_required`.
- If there is an active session but there is no consent record for this client
  and user that covers the requested scopes, respond per §3.2 with
  `consent_required`.
- If there is an active session and the consent record covers the requested
  scopes, issue the code without any interaction.

A request with `prompt=none` therefore has exactly three outcomes: code,
`login_required`, or `consent_required`. Rendering a page is never one of them.

### §7.2 Explicit `prompt=consent`

When `prompt` contains `consent`, a consent page must be shown even when a
covering consent record exists. If the user approves, the record is refreshed
and the code is issued.

`prompt=login` requires the user to authenticate again before consent is
evaluated.

### §7.3 When a consent record covers a request

A consent record covers a request only when every requested scope token is
present in the record and the record belongs to the same user and client.

- Consent to a narrower set does NOT cover a wider request. A request whose
  scopes are not a subset of the recorded scopes must show the consent page
  again (or, under `prompt=none`, produce `consent_required`).
- Consent to a wider set DOES cover a subset request; the user is not asked
  again for scopes they already approved.
- Consent is per scope set, not per client. A prior approval of any scope does
  not by itself authorize a different scope.

### §7.4 Recording consent

Consent is recorded for the authenticated user and the client, keyed by the
scope set that was approved. A later approval replaces the previous record for
that user and client.

### §7.5 Declining

If the user declines on the consent page, the response is a redirect per §3.2
with `error=access_denied`, carrying `state` when supplied, and no code.

## §8 Authorization response

### §8.1 Code issuance

When the request is approved and consent is satisfied, the server issues a
code per `docs/token-spec.md` and redirects to the client redirect endpoint
with `code` and, when supplied, `state`.

### §8.2 Redirect status

The success redirect uses HTTP 302.

### §8.3 Location construction

Response parameters are appended to the registered redirect URI's query
component. Existing query parameters on the registered URI are preserved.

### §8.4 `state`

When `state` was supplied on the request, it must appear unchanged in every
authorization response, including error redirects under §3.2 and user-declined
responses under §7.5. The value is treated as opaque and must not be
normalized, trimmed, re-encoded beyond standard query encoding, or dropped.

When `state` was not supplied, no `state` parameter is emitted.

## §9 Confidential clients

A confidential client authenticates at the token endpoint. Its authorize
request is otherwise processed identically, except that PKCE is optional
(§5.3). PKCE, when present for a confidential client, is validated under §5.2
and §5.1.
