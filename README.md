# proxyauth

proxyauth is the ext_authz sidecar that sits in front of the API gateway. For
every inbound request it:

1. strips any identity headers the client supplied,
2. finds the route that governs the request,
3. verifies the bearer token,
4. decides allow or deny, consulting an upstream authorizer when a decision is
   not cached,
5. on allow, writes the identity headers the gateway trusts, and returns 401,
   403 or 503 otherwise.

It runs next to the gateway at high request rates, so decisions are cached and
the policy table is reloaded on change.

## Layout

- `bin/proxyauthd` — daemon entry point.
- `lib/policy/load.js` — reads the policy file and key material.
- `lib/policy/store.js` — holds the active policy and performs reloads.
- `lib/route/match.js` — compiles routes and selects the route for a request.
- `lib/token/verify.js` — validates bearer tokens and their claims.
- `lib/headers/forward.js` — strips inbound identity headers and builds the
  headers sent upstream.
- `lib/decision/cache.js` — the bounded decision cache.
- `lib/server/handler.js` — the request handler tying the above together.
- `docs/` — the normative behaviour model.
- `testdata/` — sample policy and public keys.

## Running

```sh
node bin/proxyauthd --policy testdata/policies.json --keys testdata/keys
```

The daemon logs the policy version on load and exits non-zero if the policy
cannot be read.

## Tests

```sh
node --test
```
