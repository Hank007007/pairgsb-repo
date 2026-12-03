# hydratag-revive

A checkpoint data converter for a workflow engine. While the engine runs it
writes its variable tree as JSON checkpoints; when the engine resumes,
`hydratag-revive` migrates the checkpoint to the current format version and
revives tagged values into live classes.

## Layout

```
config/hydratag.json       engine configuration (format target, quotas)
docs/checkpoint-format.md  normative checkpoint format
docs/restore-policy.md     normative restore policy
docs/design.md             architecture and invariants
src/registry.js            tag registry
src/builtins.js            built-in value classes
src/migrate.js             version migrations
src/codec/revive.js        tag revival and checkpoint wrapper
src/codec/digest.js        canonicalisation and digest
src/store/quota.js         node / depth / byte accounting
src/store/restore.js       restore pipeline
src/index.js               public entry point
test/                      node:test suite
```

## Checkpoint shape

```json
{
  "formatVersion": 2,
  "meta": {},
  "digest": "…",
  "root": {
    "total": { "$t": "core.money", "v": { "amount": 1200, "currency": "CNY" } }
  }
}
```

## Usage

```js
import { createRegistry, restoreCheckpoint } from './src/index.js';
import config from './config/hydratag.json' with { type: 'json' };

const registry = createRegistry();
const { value, report } = restoreCheckpoint(checkpointBody, { registry, config });
```

## Tests

```sh
node --test
```

Standard library only; no dependencies to install.
