# segseal-jose-intake

Compact JWE intake layer for the segseal partner profile.

The layer accepts a JWE compact serialization, decodes the protected header,
selects the content encryption key by `kid`, decrypts the content with
AES-256-GCM and hands the resulting claims document to the caller.

Only the profile accepted by the partner is supported: `alg: "dir"` with
`enc: "A256GCM"`. Everything else is out of scope.

## Layout

| File | Responsibility |
|---|---|
| `lib/compact.js` | five segment split and base64url encoding/decoding |
| `lib/headers.js` | protected header parsing, `crit`, `alg`/`enc`, `kid` key selection |
| `lib/crypto.js` | AAD assembly, AES-256-GCM decryption, tag length |
| `lib/intake.js` | `open()` entry point and the debug-only `peek()` |
| `docs/jwe-profile.md` | profile rules the intake layer is expected to enforce |

## Behaviour

`open(token, keyring)` returns the claims object. `keyring` is a `Map` from
`kid` to a 32 byte key.

`peek(token)` returns the parsed protected header. It is a debugging aid and is
not used on the production path.

See `docs/jwe-profile.md` for the normative rules the intake layer implements,
and `docs/design.md` for the intended behaviour and its rationale.

## Running

```
node --test
```

The test suite is dependency free and uses `node:test` with the built-in
`node:assert` module. No packages need to be installed.
