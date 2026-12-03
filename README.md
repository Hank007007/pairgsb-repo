# secretroll

Internal IdP client secret rotation and verification service.

A client is registered once and receives a `clientId` together with an opaque
secret shaped like `sr_<env>_<slug>_<random>`. The service stores only an HMAC
of the secret plus a lookup prefix used to find candidate versions. Rotation
issues a new secret immediately while the previous one stays usable for a short
overlap window; revocation takes effect at once. The token endpoint verifies
presented secrets through a short-lived in-process result cache, and every
issuance, rotation and revocation is written to a separate audit log.

## Layout

```
src/
  secret/
    parse.js    secret format: segments, lookup prefix
    store.js    client and secret-version state
    verify.js   secret verification
    cache.js    verification result cache
    rotate.js   rotation and overlap window
  api/
    token.js    token endpoint (cache + verification)
  audit/
    audit.js    append-only JSON Lines audit sink
  index.js      public exports
docs/
  client-secret.md   normative client secret behaviour
  ops-runbook.md     operational procedures
test/                node:test suites
```

## Requirements

- Node.js 20 or newer.
- No third-party dependencies; only `node:crypto`, `node:fs` and the standard
  library are used.

## Usage

```js
import {
  createStore,
  createCache,
  createAuditLog,
  rotate,
  handleToken,
} from './src/index.js';

const store = createStore({ pepper: process.env.SECRET_PEPPER });
const cache = createCache();
const audit = createAuditLog({ file: './audit-log/audit.jsonl' });

const { clientId, secret } = store.createClient({ slug: 'acme-portal' });

handleToken({ store, cache, clientId, secret, audit });
// -> { status: 200, body: { active: true, versionId: 'sv_...' } }

const rotated = rotate({ store, clientId, audit });
// -> { secret: 'sr_prod_acme-portal_...', version, client }
```

## Tests

```
node --test
```

The suites use only `node:test` and `node:assert/strict`. They run against an
injected clock and an injected pepper, so they are deterministic.
