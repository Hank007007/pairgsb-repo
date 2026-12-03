# sockcustody

A local privileged broker that decides whether a peer process may perform a
privileged action. It listens on a unix socket, reads the peer's kernel
credentials, and evaluates the request against a JSON policy.

The broker does not perform the action. It answers `allowed` or `denied`, and
the caller acts only on `allowed`.

## Layout

```
cmd/sockcustodyd        daemon
cmd/sockcustodyctl      one-shot client
examples/scenarios      renders decisions for synthetic peers
internal/peer           peer credentials and subject construction
internal/policy         policy loading, matching, evaluation
internal/broker         request handling, sessions, cache, audit, reload
docs/peer-authz.md      normative authorization rules
docs/incident-reports.md background incidents
docs/design.md          implementation overview
```

## Building and testing

```
go build ./...
go test ./...
```

Only the Go standard library is used.

## Running

```
sockcustodyd -policy /etc/sockcustody/policy.json -socket /run/sockcustody.sock
```

Options:

| Flag | Meaning |
|---|---|
| `-socket` | unix socket path |
| `-policy` | policy file |
| `-audit` | append audit events as JSON lines to this file |
| `-proc-root` | read process data under this root instead of `/proc` |
| `-reload-interval` | policy file poll interval |
| `-cache-ttl` | decision cache entry lifetime |
| `-socket-mode` | socket file mode, octal |
| `-print-policy` | print a policy summary and exit |

Send one request:

```
sockcustodyctl -socket /run/sockcustody.sock -action disk.read
```

## Observing decisions

`examples/scenarios` runs a set of synthetic peers through the full pipeline
and prints the outcome for each. It needs no privileges and no live devices:

```
go run ./examples/scenarios
```

## Policy format

See `examples/policy.json`. A policy has a `default` effect and a list of
rules. A rule names an `action`, an `allow` boolean, a numeric `priority`, and
any subset of `uid`, `gid`, `groups`, `exe`, and `cgroup`. Conditions within a
rule are conjunctive.

## License

Internal tooling; no license declared.
