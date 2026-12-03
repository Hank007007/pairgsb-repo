# Design

This is a short architecture note for `prooftether`. It describes the shape of
the component, its invariants, and how the pieces fit together. The normative
rules for each check are in `token-validation.md` and `dpop-verification.md`.

## Purpose

`prooftether` is the resource-server side of an internal API. Clients obtain
access tokens from the authorization server and present them together with a
DPoP proof. The service decides whether a request may proceed to the resource
handler.

## Request pipeline

```
                     ┌─────────────────────┐
Authorization ──────▶│ parse header        │
                     └─────────┬───────────┘
                               ▼
                     ┌─────────────────────┐
                     │ verify access token │   jwt/verify.js + jwt/jwks.js
                     └─────────┬───────────┘
                               ▼
                     ┌─────────────────────┐
                     │ verify DPoP proof   │   dpop/verify.js + dpop/replay.js
                     └─────────┬───────────┘
                               ▼
                     ┌─────────────────────┐
DPoP ───────────────▶│ bind key to cnf.jkt │   dpop/thumbprint.js
                     └─────────┬───────────┘
                               ▼
                     ┌─────────────────────┐
                     │ route handler       │
                     └─────────────────────┘
```

The order matters. The access token is authenticated first because its claims
(`aud`, `iss`, `exp`, `scope`, `cnf`) decide whether the request is addressed
to this service at all. The proof is verified second, and only the key that
actually verified the proof is used for the binding check in the final step.

## Modules

### `jwt/jwks.js`

Owns the signing key set. Responsibilities:

- fetch the JWKS from the configured URL;
- cache the result for a bounded lifetime;
- select the verification key for a token header;
- refresh when a token names a key that is not in the cached set.

The key set is read-mostly: requests only ever read the current snapshot, and
a refresh replaces the snapshot atomically. A refresh that fails leaves the
previous snapshot in place.

### `jwt/verify.js`

Verifies the access token: structure, algorithm, signature, temporal claims,
issuer, audience, and scope. It depends on `jwks.js` for key material and never
holds its own copy of keys.

### `dpop/verify.js`

Verifies the proof: JOSE header, signature with the embedded key, `htm`, `htu`,
`iat`, `jti`, and `ath`. It returns the verified proof header and an opaque
description of the key that verified it, so that the caller can perform the
binding check without re-parsing or re-trusting anything from the request.

### `dpop/thumbprint.js`

Computes RFC 7638 thumbprints for public keys, both from a JWK object and from a
CryptoKey/KeyObject. The thumbprint is the sole link between a proof key and an
access token.

### `dpop/replay.js`

Records consumed proof identifiers. The store is scoped per proof key, and
consumption is atomic with respect to concurrent requests. Entries expire with
the proof's own validity window.

### `server/handler.js`

The request pipeline. Reads the `Authorization` header, invokes token
verification, invokes proof verification, performs the binding check, and
finally dispatches to the route handler with the authenticated principal.

## Invariants

These must hold for every admitted request:

1. **One key.** The signature on the access token and the binding check refer
   to key material the server itself selected or verified; nothing trusted
   comes from the request except what has been checked.
2. **One principal.** The proof key's thumbprint equals the token's `cnf.jkt`.
   A valid token and a valid proof that belong to different principals are not
   a valid request.3. **No reuse.** A `(proof key, jti)` pair is consumed at most once.
4. **Exact targets.** Method and URI in the proof describe the request being
   served, under the normalization in `dpop-verification.md` §2.3.
5. **No fallbacks.** A token without a binding is not a bound token; there is
   no alternate admission path.

## Data flow of a request

```
{
  method, url,
  headers: {
    authorization: "DPoP <jwt>",
    dpop: "<jwt>"
  }
}
```

1. `handler.handle` parses `Authorization` into scheme and token.
2. `jwt.verifyAccessToken({ token, issuer, audience, scope, jwks })` returns
   `{ header, payload }` or throws a categorized error.
3. `dpop.verifyProof({ proof, method, url, accessToken, replay })` returns the
   proof header (including the public JWK) or throws.
4. `handler` computes the proof key's thumbprint and compares it with
   `payload.cnf.jkt`.
5. The route handler receives `{ payload, proof, jkt }`.

## Configuration

| Name | Default | Meaning |
|---|---|---|
| `issuer` | — | expected `iss` |
| `audience` | — | expected `aud` member |
| `jwksUrl` | — | JWKS endpoint |
| `jwksCacheMs` | 600000 | key set cache lifetime |
| `proofMaxAgeSec` | 300 | proof freshness window |
| `clockSkewSec` | 60 | allowed future skew |
| `replayStore` | in-memory | proof identifier store |

## Testing

The test suite uses `node:test` and `node:assert`. Each module has a focused
suite; the handler suite exercises the pipeline end to end with generated keys.
Tests generate their own key material at run time and do not depend on the
network.
