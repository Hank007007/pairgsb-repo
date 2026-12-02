# metriselect

Query assembly for the monitoring dashboard. The front end submits a metric name
plus an ordered list of label filters; `metriselect` renders the PromQL
selector, applies the tenant policy, and memoises the resulting query plan for
the query gateway.

## Layout

```
docs/selector-spec.md      design reference (escaping, grammar, policy, budgets, cache)
internal/promql/           selector rendering (escape.go, builder.go)
internal/policy/           allow lists, matcher policy, size budget
internal/cache/            in-process plan cache
engine.go                  ties rendering and caching together per tenant policy
cmd/metriselect/           JSON-in / JSON-out command line front end
examples/request.json      sample request for the CLI
```

## Build and test

```
go build ./...
go test ./...
```

## Command line

```
go run ./cmd/metriselect -in examples/request.json
```

The request is a JSON object with `metric`, `policy_ver`, and `matchers`, each
matcher carrying `key`, `op` and `value`. The output is the JSON query plan
(`Metric`, `Query`, `MatcherCount`, `Truncated`, `PolicyVer`). Without `-in`
the request is read from stdin.

The CLI uses a small built-in demo policy; library callers supply their own
`policy.Policy` via `metriselect.New`.
