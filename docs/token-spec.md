# token-spec — authorization code redemption

This document is normative for `POST /token` with `grant_type=authorization_code`.

## §1 Request

The token endpoint accepts `application/x-www-form-urlencoded` bodies with:

| parameter | requirement |
| --- | --- |
| `grant_type` | `authorization_code` |
| `code` | the authorization code |
| `client_id` | the client the code was issued to |
| `redirect_uri` | when the authorize request carried one |
| `code_verifier` | when PKCE was used at authorize time |

Confidential clients authenticate with HTTP Basic or with `client_id` and
`client_secret` in the body.

## §2 Validation

The server must validate the code as an authorization grant.

### §2.1 Existence and expiry

An unknown, malformed, expired, or previously redeemed code is rejected with
`invalid_grant`.

### §2.2 Single use

An authorization code is redeemable exactly once. On the first successful
redemption it must be invalidated before or atomically with issuing tokens. A
second redemption attempt is `invalid_grant`, even within the code's lifetime.

### §2.3 Client binding

The code is bound to the `client_id` it was issued for. A redemption that
presents a different `client_id` is rejected with `invalid_grant`. The code
must not be redeemed by another client even if that client learns the value.

### §2.4 Redirect URI binding

The code is bound to the `redirect_uri` used in the authorize request. The
redeeming request must present the same value. A missing or different
`redirect_uri` is rejected with `invalid_grant`.

### §2.5 PKCE binding

When the code carries a `code_challenge`, the redeeming request must present
`code_verifier` such that `BASE64URL(SHA256(ASCII(code_verifier)))` equals the
`code_challenge` exactly. A missing or mismatched verifier is rejected with
`invalid_grant`.

The comparison is exact, with no length shortcut or truncation.

### §2.6 Failure shape

All failures in this section return HTTP 400 with `Content-Type:
application/json` and `{ "error": "invalid_grant", "error_description": ... }`.
The description must not reveal which check failed in a way that helps guess a
code.

### §2.7 Check order

The checks are applied in this order: existence and expiry, client binding,
redirect URI binding, PKCE binding, single-use. A failure at any step is
`invalid_grant`.

## §3 Success

On success the server returns a token response containing `access_token`,
`token_type` (`Bearer`), `expires_in`, the scopes granted, and — when
`offline_access` was granted — a `refresh_token`. The authorization code is
consumed.

## §4 No partial credit

If any check in §2 fails, no tokens are issued, and the code is not consumed by
a failed attempt that failed before the client binding is established.
