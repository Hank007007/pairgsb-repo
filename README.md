# ddlsieve

Generate PostgreSQL and MySQL migration scripts from a declarative tenant
schema, then execute them statement by statement in a transaction.

## Build

```
go build ./...
go test ./...
```

## Usage

```
ddlsieve -dialect postgres -in schema.json -out migration.sql
ddlsieve -dialect mysql    -in schema.json
```

`-in -` reads from standard input, `-out -` writes to standard output.

### Input

```json
{
  "tables": [
    {
      "name": "customers",
      "operation": "create",
      "columns": [
        {"name": "customer_id", "type": "string", "not_null": true},
        {"name": "note", "type": "text", "default": "n/a"}
      ]
    }
  ]
}
```

`operation` is `create` or `alter` (default `alter`). Portable column types:
`text`, `string`, `integer`, `bigint`, `boolean`, `timestamp`, `json`,
`decimal`.

## Layout

| Path | Responsibility |
|---|---|
| `cmd/ddlsieve` | command-line entry point |
| `internal/schema` | declarative model and parsing |
| `internal/policy` | tenant field-name policy |
| `internal/render` | dialect-neutral script construction |
| `internal/dialect` | per-dialect type mapping, quoting and check rendering |
| `internal/exec` | statement splitting and transactional execution |

## Documentation

* [`docs/ddl-spec.md`](docs/ddl-spec.md) — normative behaviour
* [`docs/design.md`](docs/design.md) — module design and data flow
