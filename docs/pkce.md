# PKCE

Consentloom uses PKCE (RFC 7636) to bind authorization codes to the client
instance that started the flow. This document states the required checks. It
does not prescribe how they are implemented.

## 1. Client requirements

### 1.2 Public clients must present a challenge, and only `S256`

A client registered with type `public` **must** send `code_challenge` and
`code_challenge_method` on every authorization request. The only accepted
method is `S256`. A request from a public client that omits the challenge, or
that names any method other than `S256`, is rejected.

Confidential clients may use PKCE; when they do, the same method rule applies.
When a confidential client does not use PKCE it is not required to send a
challenge.

Only a client registered with type `device` may complete the flow with no
`code_challenge` at all; see `clients.md` §1.3. The decision about whether a
missing challenge is acceptable is governed by the registered client type, and
that decision must be the same one used everywhere in the endpoint.

### 1.4 Challenge syntax

The `code_challenge` value is the base64url encoding (RFC 4648 §5, **no
padding**) of the SHA-256 digest of the verifier. It is therefore:

- between **43 and 128** characters long, inclusive;
- composed only of the base64url alphabet `A-Z`, `a-z`, `0-9`, `-` and `_`.

Values shorter than 43 characters or longer than 128 characters are rejected.
Characters outside the base64url alphabet — in particular the standard-base64
`+`, `/` and `=` — are rejected. A challenge value is validated on its own; it
is not silently re-encoded or truncated to fit.

The `plain` transformation is not accepted for any client.

### 1.6 Authorization codes are single-use

An authorization code may be redeemed at the token endpoint at most once. The
grant store is responsible for the record that makes this possible: when a
new code is issued for the same user and client, any earlier code still
outstanding for that pair is marked as superseded, so a later redemption of
the earlier code fails. The token endpoint enforces single use on redemption;
the store must not leave multiple live codes for the same user and client.

## 2. What the endpoint stores with the code

The code record carries the redirect URI it was issued for, the **granted
scope set** (not the raw request text), the PKCE challenge and method that
were validated, and the user. It does not need to retain the `state`; `state`
belongs to the redirect and is not part of the code's authority.
