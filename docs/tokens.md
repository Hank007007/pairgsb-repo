# Token Validation

proxyauth accepts bearer tokens in the `Authorization` header. This document
defines what makes a token acceptable and what its claims mean.

## §1 Claims

### §1.1 Structure

A token is a JWT: header.payload.signature, each part base64url encoded. A
token that is not exactly three parts is invalid.

### §1.2 Signature

The signature is verified against a key from the configured key set. The
algorithm named in the token header must be one this service supports (§3).

### §1.3 Audience

The route declares an `audience`. The token's `aud` claim must be an array that
**contains a value exactly equal to** the route audience.

- A substring match is not sufficient. A token aud of `svc-api-internal` does
  not satisfy a route audience of `svc-api`.
- A token aud of `svc-api` does satisfy a route audience of `svc-api`.
- A missing or non-array `aud` claim is invalid.

### §1.4 Issued at

If `iat` is present it must be a number. It is used only for logging; it does
not affect validity.

### §1.5 Not before and expiry

Validity is evaluated against the current instant `now`, in seconds, with a
**30 second clock-skew allowance** applied to the not-before boundary.

- If `nbf` is present, the token is rejected when `nbf` is later than
  `now - 30`. The 30 second margin is what keeps a slightly fast issuer from
  being rejected; a token whose `nbf` is further ahead than that is not yet
  valid.
- If `exp` is present, the token is expired when `exp` is at or before the
  current instant. A token whose `exp` equals `now` is expired.
- A token with neither claim is accepted on this axis, but tokens issued by
  this system always carry `exp`.

### §1.6 Subject

`sub` is required and must be a non-empty string. It becomes the subject for
denial checks and for identity headers.

## §2 Scopes

### §2.1 Encoding

The `scope` claim is a single string whose values are **space separated**. A
comma separated string is a single scope token as far as this service is
concerned.

### §2.2 Exact matching, no prefix

A route requires a set of scopes. The token satisfies a required scope only
when the token declares a scope that is **character-for-character equal** to
it.

- `repo:read` does **not** satisfy a requirement for `repo:readwrite`.
- `repo:readwrite` does **not** satisfy a requirement for `repo:read`.

The check is per required scope: every scope the route requires must be
present, exactly, among the token's scopes.

## §3 Algorithms and keys

### §3.1 Accepted algorithms

Only **RS256** and **ES256** are accepted.

- `alg: none` is always rejected. A token with no signature is never valid.
- Any `HS*` algorithm (HS256, HS384, HS512) is rejected. An asymmetric public
  key must never be used as an HMAC secret, and an HMAC token must never be
  accepted on a route that expects asymmetric signatures.

### §3.2 Signature verification

The token is accepted only when the signature validates over
`header.payload` under the selected key and the declared algorithm.

### §3.3 Key type

An RS256 token must be verified with an RSA key; an ES256 token with an EC
(P-256) key. A key of the wrong type is not a valid match.

### §3.4 Key selection by `kid`

The token header carries a `kid`. The key set is a mapping from `kid` to key
material. The token's `kid` must resolve to a key in that mapping.

- If `kid` is missing, the token is rejected.
- If `kid` names a key that is not configured, the token is rejected. The
  service must **not** fall back to the first key in the set or to any other
  key.
