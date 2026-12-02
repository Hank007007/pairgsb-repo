# yamlgrit

`yamlgrit` is the manifest loader used by the internal release platform. It
turns a `ServiceManifest` (YAML) into a `WorkloadSpec`, runs admission checks,
then combines the platform-managed base manifest with one or more per
environment overlay files.

## Layout

| Package | Responsibility |
| --- | --- |
| `internal/yaml` | YAML subset parser: block mappings/sequences, scalars, anchors, aliases, merge keys |
| `internal/decode` | Loader, alias expansion, node-tree to generic value conversion |
| `internal/normalize` | Key normalization and scalar normalization |
| `internal/overlay` | base + overlay merge |
| `internal/policy` | admission checks |
| `internal/spec` | `WorkloadSpec` and its nested types |
| `cmd/load` | CLI pipeline |

## Usage

```sh
go run ./cmd/load -manifest testdata/base.yaml
go run ./cmd/load -manifest testdata/base.yaml -overlay testdata/overlay-prod.yaml -strict
```

Flags:

| Flag | Meaning |
| --- | --- |
| `-manifest` | path to the base ServiceManifest (required) |
| `-overlay` | path to an overlay manifest, may be repeated; applied in order |
| `-strict` | reject unknown fields |
| `-json` | print the resulting `WorkloadSpec` as JSON |

Exit codes: `0` success, `1` manifest error or admission rejection, `2` usage
error.

## Specification

- [`docs/decode-rules.md`](docs/decode-rules.md) — decoding and normalization rules
- [`docs/admission-policy.md`](docs/admission-policy.md) — admission policy
- [`docs/DESIGN.md`](docs/DESIGN.md) — architecture and required behaviour

## Tests

```sh
go test ./...
```
