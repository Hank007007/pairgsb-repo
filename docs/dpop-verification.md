# DPoP proof verification

This document defines how `prooftether` validates the DPoP proof presented
alongside a DPoP-bound access token, and how the proof key is bound to the
token. It describes required behavior; it does not prescribe an implementation.

References: RFC 9449 (OAuth 2.0 Demonstrating Proof of Possession) and RFC 7638
(JSON Web Key Thumbprint).

## 1. Proof transport

### 1.1 Header

The proof is a single JWT carried in the `DPoP` request header. The header must
appear exactly once. A request with zero `DPoP` headers, or with more than one,
is rejected.

### 1.2 Size

Proofs are small. A proof header larger than the configured limit (8 KiB by
default) is rejected before parsing.

## 2. Proof structure

### 2.1 JOSE header

The protected header must contain:

- `typ` equal to `dpop+jwt`, compared case-insensitively,
- `alg` naming an asymmetric signature algorithm in the allowlist of
  `token-validation.md` §2.1,
- `jwk`, a public key in JWK form.

The `jwk` member must describe a public key only. Members that carry private
key material (`d`, `p`, `q`, `dp`, `dq`, `qi`, `k`) cause the proof to be
rejected. The `jwk` must not be a symmetric key (`kty` `oct`).

The proof is never verified with a key taken from anywhere but its own header.

### 2.2 Signature

The signature covers the exact bytes of
`base64url(header) + "." + base64url(payload)`, verified with the key from the
header and the algorithm named in the header. A proof whose `alg` does not
match the key type (for example `ES256` with an RSA key, or `RS256` with an EC
key) is rejected.

### 2.3 `htu`

`htu` names the HTTP URI the proof was made for. It is compared with the URI of
the request being served, after normalizing both sides with the same procedure:

1. Split the URI into scheme, authority, path, and query.
2. Lowercase the scheme.
3. Lowercase the host. Strip a default port — port 443 for `https`, port 80
   for `http`. A non-default port is kept and compared numerically.
4. Percent-decode unreserved characters in the path and remove dot segments.
   The path comparison is byte-exact after this normalization; `/v1/items` and
   `/v1/items-evil` are different paths, and a trailing slash is significant.
5. The query string is compared as a whole: it is present or absent in both
   URIs, and when present there is no query normalization — parameter order,
   encoding, and repeated parameters all matter. An empty query (`?`) is
   treated as no query.

The comparison is exact equality of the normalized forms. A prefix match, a
substring match, or a comparison that drops the query is not acceptable: a
proof made for one resource must not authorize a different resource on the
same host.

### 2.4 `htm`

`htm` is the HTTP method of the request the proof was made for. It is compared
case-sensitively with the method of the request being served. `get` does not
match `GET`. Proxies may uppercase methods before forwarding; normalization of
the *request* method follows the transport, but the value in the proof must
equal the value being served.

### 2.5 `iat`

`iat` is required and numeric. The proof must be recent: an `iat` older than the
configured freshness window (300 seconds by default, per §3.4 the same window
bounds acceptance) is rejected, and an `iat` in the future beyond the allowed
clock skew (60 seconds by default) is rejected. A proof with a non-numeric or
missing `iat` is rejected.

The proof's own window is authoritative for the proof: acceptance is bounded by
`iat` and the configured window, not by any timestamp taken from elsewhere.

### 2.6 `jti`

`jti` is required and must be a non-empty string. It identifies the proof
uniquely for its signer and is used for replay detection (§3.4).

## 3. Binding to the access token

### 3.1 `ath`

`ath` binds the proof to the access token that accompanies it. It is the
base64url encoding, without padding, of the SHA-256 digest of the ASCII bytes
of the access token **as presented in the `Authorization` header** — that is,
the complete JWT, `header.payload.signature`, exactly as received. The two
leading segments alone are not the access token; hashing `header.payload` does
not bind the signature and is not acceptable.

The comparison is constant-time where the platform allows it. A proof whose
`ath` is absent, malformed, or does not match the presented token is rejected.

### 3.2 Relationship to §3.1 of the token rules

The access token must itself have passed `token-validation.md` before `ath` is
meaningful. `ath` does not authenticate the token; it proves that the holder of
the proof key is the party the token was issued to.

### 3.3 Binding direction

The binding is between the *proof key* and the *token's* `cnf.jkt`. The token
does not prove anything about the key by itself: the value in `cnf.jkt` is a
claim made by the authorization server, and the server must recompute the
thumbprint of the key that actually verified the proof and compare that with
the token's claim. Comparing the token's claim with a key supplied in the
request would accept any token that names a key the caller also presents.

### 3.4 `jti` replay window

Replay protection is scoped **per proof key**. Two different clients may use
the same `jti` value; that is not a replay. The store key is the tuple of the
proof key's thumbprint and the `jti`.

An entry is retained for the proof's validity window: from `iat` until
`iat` plus the configured freshness window. An entry created for one key does
not expire because another key's proof expired, and it does not outlive the
proof it guards. Retention is at least as long as the proof could be accepted,
so a replayed proof can never find its entry gone.

Consumption is atomic: when two requests carrying the same `(key, jti)` are
processed concurrently, exactly one may proceed. A check-then-record sequence
that yields to the event loop between the two steps is not atomic and admits
both.

## 4. Binding check

### 4.1 Thumbprint

The proof's key is summarized with an RFC 7638 JWK thumbprint:

- only the required members of the key type are included: `kty`, and for RSA
  `n` and `e`; for EC `crv`, `x`, and `y`; for OKP `crv` and `x`;
- optional and descriptive members (`kid`, `use`, `key_ops`, `alg`, `x5c`,
  `x5t`, and anything else) are excluded;
- members appear in lexicographic order of their names, with no whitespace;
- the UTF-8 bytes of that JSON object are hashed with SHA-256;
- the digest is encoded with base64url and no padding.

The result is 43 characters long for SHA-256.

### 4.2 `cnf.jkt`

The thumbprint of the key that verified the proof must equal
`cnf.jkt` from the access token, compared as exact strings. This is the only
check that ties the token to the proof. If the token was issued to a different
key, or the proof was signed by a different key, the values differ and the
request is rejected, even when both the token and the proof are individually
well-formed and correctly signed.

The thumbprint used for this comparison is the one computed from the key that
verified the proof, after the key's public parameters were validated. A proof
key carrying extra members that would change a naive serialization must still
produce the canonical thumbprint.

## 5. Failure outcomes

| Condition | Caller-visible outcome |
|---|---|
| Missing, duplicated, or oversized `DPoP` header | `invalid_request` |
| Proof fails §2 | `invalid_dpop_proof` |
| `(key, jti)` already seen | `invalid_dpop_proof` |
| `ath` missing or mismatched | `invalid_dpop_proof` |
| `cnf.jkt` missing, malformed, or different | `invalid_token` |

As with token validation, the caller learns only the category, never which
check failed.
