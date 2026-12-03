# relabel

`relabel` sits in front of the internal ticketing system. It owns the *session*
that a signed-in user carries while browsing, and it re-derives the *role
labels* attached to that session every time a request needs an authorization
decision.

A session is a small record:

- a user id
- the current tenant
- a bag of role labels such as `role=agent`, `role=admin`, `tenant:acme`
- the two label sources (what the identity provider asserted at login, and what
  the operations console has layered on top of it)
- creation and last-activity timestamps
- a monotonically increasing version number

Downstream access tokens are minted from a session and carry a snapshot of the
labels that were valid at mint time. Policies are written in a small text DSL
and evaluated against the *current* combined labels, never against a stale
snapshot.

## Layout

```
cmd/relabel            tiny demo binary: build a session, evaluate a policy
internal/session       session store, label reconciliation, expiry
internal/token         downstream token minting and revocation
internal/policy        policy DSL parser and evaluator
internal/server        request middleware that ties the pieces together
docs/                  normative behaviour and incident history
```

## Build and test

```
go build ./...
go test ./...
go run ./cmd/relabel
```

The demo binary prints the decisions for a couple of hand-built sessions and
is useful for poking at the DSL.

## Reading order

1. `docs/reconcile.md` — the normative rules. This document wins whenever code
   and prose disagree.
2. `docs/incident-reports.md` — two production incidents that motivated the
   rules.
3. the packages, starting at `internal/session`.

## Policies

A policy file is a sequence of rules:

```
permit(principal, action, resource) when { principal.roles.contains("admin") };
forbid(principal, action, resource) when { principal.roles.contains("suspended") };
```

An empty file, or a file with no matching rule, denies.
