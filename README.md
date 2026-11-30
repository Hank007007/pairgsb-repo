# keymint

keymint issues and verifies API keys for a multi-tenant SaaS platform.

A tenant mints a key in the control panel for one of its integrations. The
key is a single string of the form `km_<env>_<id>_<secret>`. The tenant's
gateway puts it on every outbound request as

```
Authorization: ApiKey km_prod_h7k2m9qz_...
```

and calls keymint's `Verify` to learn which tenant the caller is, which
scopes the key holds, and, when the key is refused, why.

The server stores only an HMAC digest of the secret, never the secret
itself. Keys carry an environment, a set of scopes and an expiry; rotation
puts the old key into a grace window; revocation is immediate.

## Layout

```
cmd/keymintd        the service: /verify, /revoke, /audit
demo/verify         prints the decision for each key in fixtures/keys.txt
fixtures/           sample keys and records used by the demo
internal/apikey     key parsing and digest derivation
internal/store      the record index
internal/policy     scope matching
internal/verify     the verify pipeline
internal/audit      the audit sink
internal/mint       key issuance
```

## Documents

The behaviour is specified, not inferred. Read these before changing
anything in `internal/`:

| document                | covers                                              |
|-------------------------|-----------------------------------------------------|
| `docs/key-format.md`    | what a key looks like and what makes one malformed  |
| `docs/verification.md`  | the order of checks, reason codes, scope matching   |
| `docs/rotation.md`      | rotation, grace windows, peppers, epochs, caching   |
| `docs/audit.md`         | what an audit line may and may not contain          |
| `docs/incidents.md`     | the post-mortems that produced the rules above      |

## Running

```
go test ./...
go run ./demo/verify
go run ./cmd/keymintd -addr :8080
```

The demo reads `fixtures/keys.txt` and `fixtures/records.json` from the
working directory, so run it from the repository root. The daemon reads the
same record file at startup and takes pepper material from
`KEYMINT_PEPPER_V1`, `KEYMINT_PEPPER_V2` and `KEYMINT_PEPPER_V3`, falling back
to the demo values.

```
curl -H 'Authorization: ApiKey km_prod_k7m2n9qz_...' \
     'http://localhost:8080/verify?scope=read:orders'
```
