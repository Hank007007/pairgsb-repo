# keycask

A tenant-scoped secret fetching client. It pulls named secrets from a secret
broker, caches them in-process with an on-disk fallback mirror, and writes a
redacted audit log line for every broker fetch.

## Layout

```
src/
  index.js              public entry point
  broker/client.js      SecretClient: get / rotate / audit
  broker/cache.js       in-process cache + on-disk fallback mirror
  broker/redact.js      audit-log redaction
  transport/http.js     request assembly, signing, timeout, auth retry
docs/
  secret-broker.md      normative client behaviour
  design.md             component responsibilities and expected behaviour
test/                   node:test suites and a mock broker helper
```

## Usage

```js
import { SecretClient } from 'keycask';

const client = new SecretClient({
  baseUrl: 'https://broker.internal',
  tenant: 'acme',
  token: process.env.KEYCASK_TOKEN,
  logger: (line) => console.log(JSON.stringify(line)),
});

const password = await client.get('db-password');
```

## Tests

```sh
node --test
```

Only the Node standard library is used at runtime and in tests.
