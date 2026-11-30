# vaultpin

`vaultpin` is the internal service layer that sits between business processes and
Vault. Callers name a secret with a reference such as:

```
vaultpin://apps/billing/db-password
```

`vaultpin` parses the reference, decides whether the calling identity may read it,
serves it from a lease-aware cache when possible, renews dynamic credentials
before they lapse, hands back only the fields the process asked for, and writes a
structured log record that identifies the secret without exposing it.

The behavior contract lives in `docs/`:

- `docs/ref-format.md` — reference syntax, normalization, tenant comparison.
- `docs/access.md` — authorization rules, mount patterns, denial semantics.
- `docs/lease.md` — cache keys, early expiry, renewal, invalidation, logging.
- `docs/incidents.md` — incidents that shaped the contract.
- `docs/design.md` — end-to-end design summary and invariants.

## Layout

```
src/ref/parse.js        reference parsing and segment normalization
src/access/authorize.js tenant/mount authorization and mount pattern matching
src/cache/leases.js     lease-aware cache
src/lease/renew.js      renewal decisions and the background renewal sweep
src/log/fields.js       construction of structured log records
src/client.js           readSecret, the end-to-end read path
demo/read/main.js       demo runner over fixtures/
fixtures/               reference samples, grants, fake Vault responses
test/                   node:test suites
```

## Running

Requires Node.js 18 or newer. There are no third-party dependencies.

```sh
npm test        # node --test
npm run demo    # node demo/read/main.js
```

The demo loads `fixtures/refs.txt`, `fixtures/grants.json` and the fake Vault
responses in `fixtures/vault.json`. It never talks to a real Vault.

## Using the library

```js
const { readSecret, LeaseCache, createLogger } = require('vaultpin');
```

A caller supplies an identity (`{ tenant, mounts }`), a Vault client, a cache and
a logger. `readSecret(ref, options)` resolves to an object containing only the
requested fields.

The real Vault client is injected by the host process. `fixtures/fake-client.js`
implements the same small surface (`read(ref)`, `renew(leaseId)`) for local runs
and tests.
