# prooftether

`prooftether` is the resource-server half of an internal API that accepts only
DPoP-bound access tokens. A request is admitted when two independent checks
succeed:

1. the access token in the `Authorization` header is a valid JWT issued by the
   authorization server for this resource, and
2. the `DPoP` header carries a proof that belongs to the same client key that
   the access token is bound to.

Only after both checks pass is the request handed to the resource logic.

## Layout

```
docs/
  token-validation.md    access token rules
  dpop-verification.md   proof rules and key binding
  incident-reports.md    past incidents in the same deployment
  design.md              architecture and invariants
src/
  jwt/verify.js          access token verification
  jwt/jwks.js            signing key set and cache
  dpop/verify.js         proof claim verification
  dpop/thumbprint.js     JWK thumbprints
  dpop/replay.js         proof identifier store
  server/handler.js      request pipeline
  index.js               public entry point
test/                    node:test suites
```

## Running

Requires Node.js 20 or newer. No third-party dependencies.

```
node --test
```

## Status

The service is functional and the existing tests pass. The documentation in
`docs/` is the source of truth for the behavior this component must provide.
