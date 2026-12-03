# tagloom-envelope

tagloom is the shared envelope layer in front of the internal event bus.
Upstream services wrap every event in a single JSON envelope:

```json
{"id":"...","kind":"...","schema":"...","ts":1700000000000,"body":{...},"sig":"..."}
```

For each submission the intake does four things, in order:

1. verify `sig` — an HMAC-SHA256 over the canonical bytes of the envelope;
2. dispatch on `kind` to the registered body codec and decode `body`;
3. compute a digest of the canonical envelope and use it for de-duplication;
4. reject envelopes that exceed the control-plane ceilings
   (`max_depth`, `max_nodes`, `max_body_bytes`).

## Layout

```
cmd/tagloom/           tiny CLI that reads a config and submits files
internal/envelope/     parsing, canonicalization, codec registry
internal/bus/          intake order, resource budget wiring, dedup window
internal/limits/       the Budget counters shared by the parser
docs/                  the normative format and intake specs
DESIGN.md              design notes: required behaviour, no implementation
```

## Running

```
go build ./...
go test ./...
```

The CLI reads a YAML config with an `intake:` section and submits each file
named on the command line:

```
TAGLOOM_SECRET=dev-secret go run ./cmd/tagloom -config intake.yaml event.json
```

The config subset understood by the CLI is the flat mapping documented in
`docs/intake-limits.md` §1.1:

```yaml
intake:
  max_depth: 8
  max_nodes: 4096
  max_body_bytes: 65536
  dedup_window: 1024
  hmac_secret_env: TAGLOOM_SECRET
```

## Where to look

- `docs/envelope-format.md` — members, parsing rules, `kind` semantics,
  canonical form and signature coverage.
- `docs/intake-limits.md` — how the ceilings are measured, where they apply,
  and what the de-duplication key is.
- `DESIGN.md` — the behavioural contract the code is meant to satisfy.
