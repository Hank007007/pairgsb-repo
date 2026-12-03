# Access token validation

This document defines how `prooftether` validates the access token presented in
the `Authorization` header. It describes required behavior; it does not
prescribe an implementation.

The access token is a JWT signed by the authorization server. It carries the
issuer, the audience, the scopes granted to the client, and — for DPoP-bound
tokens — the confirmed key binding.

## 1. Transport

### 1.1 Header form

The token is read from the `Authorization` header. Only the `DPoP` scheme is
accepted:

```
Authorization: DPoP <access-token>
```

The scheme name is case-insensitive per HTTP, and the token value is everything
after the first space. A request without this header, with another scheme, or
with an empty token value is rejected before any token parsing happens.

### 1.2 Rejection model

Every failure described here rejects the request. The caller sees a generic
`invalid_token` outcome; the specific reason is recorded for operators only.
Error details from the token must never be echoed back to the caller.

## 2. Structure and signature

### 2.1 Algorithm allowlist and key selection

The resource server accepts a fixed set of asymmetric signing algorithms. The
allowlist is `RS256`, `RS384`, `RS512`, `PS256`, `PS384`, `PS512`, `ES256`,
`ES384`, and `ES512`.

The algorithm used to verify a token is never taken from the token itself. The
token header's `alg` is matched against the allowlist first; anything else —
including `none`, `HS256`, `HS384`, `HS512`, and any private or unrecognized
value — is rejected. Symmetric algorithms are never acceptable: the signing
keys published by the authorization server are public, so accepting an HMAC
algorithm would let anyone who can read the JWKS mint valid-looking tokens.

The verification algorithm is the one associated with the selected key in the
key set. It is at least as strong as the algorithm named in the token header:
verifying with a stronger algorithm than the one declared is acceptable,
verifying with a weaker one is not.

Key selection is driven by the token header's `kid`:

- When `kid` is present, exactly the key whose `kid` matches is used. If no
  key in the current key set matches, see §2.5.
- When `kid` is absent, a key may be used only if the key set contains exactly
  one key, or if exactly one key is usable for the declared algorithm. If the
  choice would be ambiguous, the token is rejected. The first key in the set is
  never selected merely because it is first.

A token that cannot be tied to exactly one usable key is rejected.

### 2.2 Signature

The signature is checked over the exact bytes of
`base64url(header) + "." + base64url(payload)` using the algorithm and key from
§2.1. Any failure to decode, any padding or character set violation, and any
signature mismatch rejects the token.

### 2.3 Decoding

Both JWT segments are base64url with no padding. A segment that fails to decode,
that decodes to something other than a JSON object, or that is missing `alg`,
`typ` (where required), or the claims needed below rejects the token. The
header `typ`, when present, must be `JWT` or `at+jwt`.

## 3. Registered claims

### 3.1 Temporal claims

- `exp` is required and must be in the future. A small leeway may be applied,
  but it must be bounded and documented.
- `nbf`, when present, must not be in the future beyond the same leeway.
- `iat`, when present, must not be in the future beyond the same leeway.

A token with a missing or non-numeric `exp` is rejected.

### 3.2 Issuer and audience

`iss` is required and must equal the configured issuer exactly. No prefix,
case-insensitive, or trailing-slash-tolerant comparison is permitted.

`aud` is required and must contain the configured audience for this resource
server. `aud` may be a string or an array of strings; a match is a member
comparison against that value or array. A token minted for another resource is
rejected even if it is otherwise valid.

### 3.3 Token type

Tokens that are not access tokens — for example ID tokens or refresh tokens
mistakenly presented as bearer credentials — are rejected when the header `typ`
or the `token_use` claim identifies them as such.

## 4. Authorization

### 4.1 `cnf` binding presence

A DPoP-bound access token carries:

```json
{ "cnf": { "jkt": "<base64url SHA-256 JWK thumbprint>" } }
```

The `jkt` value is the RFC 7638 thumbprint of the client's public key, encoded
with base64url and no padding. The claim names `cnf` and `jkt` are fixed by
RFC 9449 and must not be changed.

A token that reaches the DPoP verification stage without `cnf.jkt` is not a
DPoP-bound token and is rejected; there is no bearer fallback on this resource
server.

### 4.2 Thumbprint syntax

`cnf.jkt` must be a base64url string of exactly 43 characters (the unpadded
encoding of a 32-byte SHA-256 digest). Values of the wrong length or alphabet
reject the token.

### 4.3 Scope

The token must carry the scope required by the route. `scope` is a
space-delimited string (a JSON array of strings is also tolerated). Required
scopes are compared case-sensitively and must all be present.

- An absent `scope` grants nothing.
- An empty required scope set is satisfied by any token that has passed §4.1.

Missing scope rejects the request with an insufficient-scope outcome, distinct
from an invalid token.

## 5. Key set

### 5.1 JWKS source

Signing keys are published as a JWKS at the configured URL. Only keys with
`kty` `RSA` and an `alg` in the allowlist, or `kty` `EC` with curve `P-256`,
`P-384`, or `P-521`, are usable. Keys marked `use: "enc"` are not usable for
signature verification.

### 5.2 Cache

The key set is cached for a bounded time (the configured cache lifetime, 10
minutes by default). A cached set is served from memory until it expires.

### 5.3 Rotation

The authorization server rotates keys. A previously unknown `kid` is not an
error by itself: it is a signal that the cache may be stale. When a token names
a `kid` not currently present, the key set is refreshed from the JWKS endpoint
and the lookup is retried once against the fresh set. Refreshes caused by an
unknown `kid` are rate-limited so a stream of tokens with random `kid` values
cannot exhaust the authorization server.

A failed refresh leaves the previous key set in place; a successful refresh
replaces it atomically so in-flight requests see either the old or the new set,
never a partial one.

## 6. Failure outcomes

| Condition | Caller-visible outcome |
|---|---|
| No or malformed `Authorization` header | `invalid_request` |
| Token fails §2 or §3 | `invalid_token` |
| Token lacks §4.1 binding | `invalid_token` |
| Token lacks §4.3 scope | `insufficient_scope` |
| Key set unavailable and not cached | `server_error` |

None of these outcomes may reveal which specific check failed.
