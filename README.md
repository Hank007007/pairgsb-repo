# foldlatch-ident

Account identity service for the foldlatch B2B platform. It registers
handles, issues invitations, validates partner email domains, and produces
the lookup key used by the account index.

## Layout

| Path | Purpose |
|---|---|
| `cmd/identd` | HTTP service (`POST /v1/register`, `POST /v1/invites`) |
| `cmd/backfill` | rewrites account lookup keys from a persisted index |
| `internal/naming` | normalization, handle rules, partner domains, reserved names |
| `internal/httpapi` | request handling for registration and invitations |
| `internal/store` | in-memory account/invite index and JSON persistence |
| `docs/naming-rules.md` | design reference for naming behavior |

## Running

```sh
go run ./cmd/identd -addr :8080 -partners partner.com,example.org
```

Registration:

```sh
curl -s localhost:8080/v1/register \
  -d '{"handle":"alice","email":"alice@partner.com"}'
```

Invitation:

```sh
curl -s localhost:8080/v1/invites \
  -d '{"email":"bob@partner.com","handle":"bob"}'
```

The service accepts `-data` to persist the index to a JSON file. That same
file is the input to the maintenance job:

```sh
go run ./cmd/backfill -data ./data/accounts.json
```

## Tests

```sh
go test ./...
```

## Rules

See `docs/naming-rules.md` for the normalization order, rejected character
classes, partner-domain comparison, reserved-name matching, and the index key
format.
