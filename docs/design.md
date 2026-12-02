# design — consentgate

This document explains how consentgate is put together and what each part is
responsible for. It describes required behavior and boundaries. It does not
prescribe code.

Normative detail lives in:

- `docs/authorize-spec.md` — authorize request handling and error routing
- `docs/redirect-uri.md` — redirect URI registration and matching
- `docs/token-spec.md` — code redemption
- `docs/incident-reports.md` — incidents that shaped the rules

## 1 Scope

consentgate implements the authorization-endpoint half of an OAuth 2.1
authorization server with PKCE:

1. Accept and validate an authorization request.
2. Decide between issuing a code immediately, showing a consent page, or
   returning an OAuth error.
3. Record consent and issue an authorization code that is bound to the
   context in which it was issued.
4. Redeem that code at the token endpoint with the same bindings checked.

User authentication itself is out of scope. The demo server exposes a
simplified login that creates a session; production deployments would replace
it with a real identity provider.

## 2 Components

### 2.1 Client registry (`src/clients.js`)

Holds client registrations. A registration supplies the identity
(`client_id`, type), the exact redirect URIs, the set of scopes the client may
request, its default scopes, and whether `offline_access` is allowed.

The registry is the only source of truth for what a client may ask for. It
never contains patterns or wildcards.

### 2.2 Session registry (`src/sessions.js`)

Maps a user agent to an authenticated user. A request either carries a valid
session or it does not. "Valid" means the session exists and has not expired.

### 2.3 `src/authorize/request.js`

Parses the query string of `GET /authorize` into a request object and runs the
validation sequence defined in `docs/authorize-spec.md` §3.3. Its output must
distinguish three outcomes:

- **untrusted** — `client_id` or `redirect_uri` cannot be trusted. The
  consumer receives a ready-made JSON error for the user agent and must not
  redirect anywhere.
- **trusted error** — the redirect target is legitimate, but a later check
  (response type, PKCE, scope) failed. The consumer receives a redirect
  response targeting the client's redirect endpoint, with `state` preserved.
- **valid** — every check passed and the request proceeds to consent.

The request object carries the effective scope set, the PKCE challenge and
method, the prompt directives, the state value, and the redirect URI to use.

The validation order is fixed: redirect-target trust, then response type, then
PKCE, then scope. The first failure decides the response. The untrusted case
produces a JSON response and no redirect; a trusted failure produces a redirect
with `state` preserved. PKCE enforcement depends on the registered client type,
not on whether the request happened to include a challenge.

### 2.4 `src/authorize/redirect.js`

Implements `docs/redirect-uri.md`. Given a client's registered URIs and a
submitted URI, it answers match / no match. The comparison is a security
boundary: treating it as a string-prefix test, a path-prefix test, or a
host-alias test turns the endpoint into an open redirector. The single
exception is the loopback port rule, and it covers only a differing port on
the same loopback host literal, and only when the registration itself omitted
a port.

The matcher answers a boolean and never leaks registration contents into a
user-facing error.

### 2.5 `src/authorize/errors.js`

Builds OAuth error representations:

- a JSON body for untrusted-target errors (`docs/authorize-spec.md` §3.1 and §3.2);
- a redirect location that appends `error`, `error_description`, and `state`
  to a trusted redirect URI (`docs/authorize-spec.md` §3.2).

The shape of the error objects this module produces is part of the interface
between the authorize handler and the HTTP layer. Descriptions are generic by
policy.

### 2.6 `src/authorize/consent.js`

Owns the consent decision and the consent store.

Given a user, a client, and a requested scope set, it answers one of:

- **no consent needed** — a record exists for this user and client whose
  scopes cover every requested scope;
- **consent needed** — the user must approve;
- **silent failure** — under `prompt=none`, no interactive page is allowed, so
  the outcome is `login_required` or `consent_required`.

The decision depends on scope coverage (§7.3), not on mere existence of a
record. `prompt=consent` forces approval; `prompt=login` requires
re-authentication first. A request for a wider scope than was approved must
not be granted silently.

Recording approval stores the user, the client, and the approved scope set.

### 2.7 `src/authorize/code.js`

Creates and stores authorization codes and looks them up. A stored code
records at least:

- the client it was issued to;
- the user;
- the granted scopes;
- the redirect URI used at authorization time;
- the PKCE challenge and method when PKCE was used;
- issuance time and expiry;
- the code's one-time-use status.

This storage layout is fixed. Consumers must rely on it as-is.

### 2.8 `src/token/redeem.js`

Implements `docs/token-spec.md` §2: redeem a code exactly once, and only when
the redeeming request's `client_id`, `redirect_uri`, and PKCE verifier agree
with what the code was bound to. The PKCE check recomputes
`BASE64URL(SHA256(code_verifier))` and compares it with the bound challenge.

This module is the second line of defense. The authorize side must not depend
on it to compensate for a missing PKCE check, and it must not depend on the
authorize side to have performed one.

### 2.9 `src/server.js`

A small HTTP front end that wires the modules together:

- `GET /authorize` → request validation → consent decision → code or error;
- `POST /authorize/consent` → the consent form submission;
- `POST /token` → redemption;
- `GET /login` → demo session bootstrap;
- `GET /health`.

The HTTP layer must honor the response routing chosen by the validators: a
JSON 400 when the redirect target is untrusted, a 302 to the client with the
response parameters when it is trusted, and a rendered page only when an
interactive flow is permitted.

## 3 Authorization flow

The happy path, with the security-relevant decision points called out:

1. Parse parameters.
2. Resolve the client. Unknown client → JSON error, no redirect.
3. Match the redirect URI. No match → JSON error, no redirect.
4. Check `response_type` is exactly `code`. Otherwise → error to the client.
5. Check PKCE per client type. Public clients must present an S256 challenge;
   any non-S256 method is rejected. Otherwise → error to the client.
6. Resolve the effective scope set. Unknown or disallowed scopes → error to
   the client. `offline_access` is honored only when permitted.
7. Apply `prompt`:
   - `none` with no session → `login_required` to the client, no page;
   - `none` with a session but insufficient consent → `consent_required` to the
     client, no page;
   - `none` with a session and covering consent → issue a code;
   - `consent`, or missing consent in an interactive flow → consent page;
   - `login` → re-authenticate, then re-evaluate.
8. On approval, record consent for the approved scope set.
9. Issue a code bound to client, user, scopes, redirect URI, and PKCE.
10. Redirect to the redirect URI with `code` and the original `state`.

Any error produced from step 4 onward goes to the client redirect endpoint and
carries `state` when it was supplied.

## 4 Trust boundaries

- **Redirect target trust** is established once, at step 3, and never
  re-derived from user input afterwards. Before step 3, nothing is redirected.
- **Scope trust** comes from the registry. Requested scope is checked against
  what the client registered; it is never trusted as-is. `offline_access` has
  its own registration flag.
- **Consent trust** comes from a record that covers the requested scope set
  for that user and client. A record with different scopes is not a covering
  record.
- **Code trust** comes from the binding stored at issuance. The token endpoint
  re-checks every binding; it does not accept a code on the strength of its
  string value alone.

## 5 Error channel selection

| Condition | Channel | Redirect |
| --- | --- | --- |
| unknown/missing client, missing/mismatched redirect URI | JSON 400 to the user agent | none |
| response type, PKCE, scope errors after trust | 302 to the client redirect URI | yes |
| prompt=none without session / without covering consent | 302 with `login_required` / `consent_required` | yes |
| user declines | 302 with `access_denied` | yes |
| success | 302 with `code` and `state` | yes |

The distinction matters: routing an untrusted-target error to the submitted
redirect URI hands an attacker a redirect primitive; routing a trusted error
as JSON strands the client's flow and loses `state`.

## 6 Data lifetime

- Sessions expire.
- Codes expire quickly and are single-use.
- Consent records persist per user and client until replaced by a newer
  approval; a record is replaced by the approved scope set, not merged
  blindly.
- The registries are in-memory in this repository; persistence is out of
  scope.

## 7 Non-goals

- Token issuance for other grant types.
- Real user authentication and password handling.
- Persistence, clustering, and rate limiting.
- A consent UI beyond the minimal demo form.
