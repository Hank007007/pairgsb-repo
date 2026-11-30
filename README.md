# toksieve-markup-gate

A two-layer markup gate for user-supplied rich text. Input is tokenized once,
checked against an allow-list, and rendered back to HTML for storage.

```
raw markup ──► internal/tok      ──► tokens ──► internal/sanitize ──► stored HTML
               (scan.go, tag.go)                (policy.go, render.go)
```

- `internal/tok/scan.go` — the state machine: character data, tags, raw text
  elements and comments.
- `internal/tok/tag.go` — tag names and attribute lists.
- `internal/tok/decode.go` — character reference decoding.
- `internal/sanitize/policy.go` — the element/attribute allow-list and the
  link-value check.
- `internal/sanitize/render.go` — writes surviving tokens back to HTML.

The normative description of accepted input and required output is
[`docs/markup-policy.md`](docs/markup-policy.md). The architecture and the
invariants the two layers share are in [`docs/design.md`](docs/design.md).

## Usage

```go
out := sanitize.Sanitize(`<p>hello <a href="https://example.com/">world</a></p>`)
// out == `<p>hello <a href="https://example.com/">world</a></p>`
```

## Tests

```sh
go test ./...
```
