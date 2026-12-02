# routelathe

A small host + path router for an edge gateway. Tenants register endpoints
through the control plane; the gateway compiles each path pattern and dispatches
requests by host and path.

The routing contract is in [docs/routing-spec.md](docs/routing-spec.md).

## Usage

```js
import { Router } from './lib/index.js';

const router = new Router();

router.register({
  tenant: 'acme',
  host: 'acme.example.com',
  method: 'GET',
  pattern: '/users/:id',
  handler: (params) => ({ id: params.id }),
});

const match = router.dispatch({
  host: 'acme.example.com',
  method: 'GET',
  path: '/users/42',
});

if (match) {
  match.handler(match.params);
}
```

`dispatch` returns `{ handler, params, route }` or `null`.

## Layout

| Path | Contents |
|---|---|
| `lib/router.js` | Registration and dispatch entry point. |
| `lib/validate.js` | Pattern structure checks. |
| `lib/compile.js` | Pattern compilation. |
| `lib/params.js` | Captured-segment decoding. |
| `lib/host.js` | Host pattern matching. |
| `lib/match.js` | Route selection. |
| `lib/cache.js` | Compiled-pattern cache. |
| `test/` | `node:test` suites. |

## Requirements

Node.js 22 or newer. No runtime dependencies.

## Tests

```sh
node --test
```
