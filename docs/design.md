# sockcustody design notes

This note describes how the daemon is put together and what each part is
responsible for. The authorization rules themselves are normative and live in
`peer-authz.md`; where this note and that document disagree, `peer-authz.md`
wins. Nothing here is a substitute for the rules.

## Process shape

`sockcustodyd` runs as a privileged local service and owns a unix socket
(`/run/sockcustody.sock` by default). It has three jobs:

1. Accept a connection and learn which process is on the other end.
2. Turn the kernel's view of that process into a `peer.Subject`.
3. Decide whether that subject may perform the requested action, and record
   the answer.

It does not execute the action itself; the caller performs the operation once
the broker answers `allowed`. The broker is therefore a gate, and everything
depends on the subject it evaluates being the subject that is actually asking.

## Packages

### `internal/peer`

`Subject` is the authorization identity: pid, mapped uid and gid,
supplementary groups, executable path, and cgroup path. Its exported fields are
part of the package's contract.

`Resolve` is the only constructor. It receives the pid and the uid/gid the
connection reported, and fills in the rest from procfs. `ProcFS` abstracts the
two procfs operations the resolver needs (reading a file, reading a symlink)
so the resolver can be exercised against fixture data. `OSProcFS` reads the
live `/proc`; `DirProcFS` reads a procfs-shaped tree rooted elsewhere;
`Fixture` is an in-memory implementation used by tests and the scenario
command. All three satisfy the same contract.

Namespace translation, executable identity, and group-list completeness are
all responsibilities of this package: no other package is allowed to
interpret a raw peer credential.

### `internal/policy`

- `load.go` parses and validates the policy document. Validation is
  structural: an action is required on every rule, rule ids are unique
  (auto-assigned when absent), and path conditions must be absolute. Parsing
  does not decide ordering; it produces the rule set as written.
- `match.go` holds the predicates for a single condition: groups, executable
  path, cgroup path. These are pure functions over strings and id lists.
- `eval.go` turns a `Subject`, an action, and a `Policy` into a `Decision`.
  It is the only place that combines conditions and decides an outcome.

`Policy` also carries the version assigned when the dispatcher installs it.
The version is not part of the file.

### `internal/broker`

- `server.go` owns the listener. For each connection it obtains peer
  credentials, builds a `Session`, and answers requests in a loop.
- `session.go` represents one connected client. `revalidate` is the
  per-request path: it re-reads the process state and evaluates against the
  current policy.
- `dispatch.go` is the request entry point. `Handle` calls `authorize`,
  produces a `Response`, and records an audit event. The `authorize` signature
  (session in, decision and error out) is part of the package's contract.
- `cache.go` is an optional decision cache. It is keyed by whatever `Key`
  returns and bounded by a TTL.
- `audit.go` records outcomes in memory and forwards them to a sink. The JSON
  sink writes one event per line.
- `reload.go` watches the policy file and installs new revisions. A revision
  that fails parsing is ignored and the installed policy is left alone.

### Commands

- `cmd/sockcustodyd` wires the pieces together: load policy, start the
  reloader, listen, serve.
- `cmd/sockcustodyctl` is a thin client used to send one request.
- `examples/scenarios` renders decisions for a set of synthetic peers. It is
  how a reviewer can observe the pipeline end to end without a live container
  or a real USB device.

## Request flow

```
connection accepted
   └─ peer.ConnCred            pid, uid, gid as the kernel reports them
   └─ peer.Resolve             Subject (mapped ids, groups, exe, cgroup)
   └─ broker.NewSession        session holds the peer
request arrives (possibly much later)
   └─ dispatcher.Handle
        └─ authorize(sess, action)
             ├─ cache lookup
             └─ policy.Evaluate → policy.Decision
        └─ audit.Record
   └─ response written
```

The two boxes that matter for correctness are `peer.Resolve` and
`policy.Evaluate`: the first decides *who*, the second decides *whether*. The
broker is responsible for asking those two the right questions on every
request.

## Invariants

These are the properties the design is trying to preserve. They restate the
rules in implementation terms.

- **Subject fidelity.** Every field of a `Subject` must be derived from the
  process identified by the pid on the connection, as that process exists when
  the decision is made. A subject that was true earlier is not automatically
  true now.
- **Policy is host-side.** Policy conditions are always written in host ids.
  Anything the kernel reports in another namespace has to be translated before
  it can be compared.
- **Complete inputs.** A subject that is missing groups, or whose group list
  was cut short, is not the peer. Partial data is not treated as if it were
  complete.
- **Ordering is a property of evaluation, not of the file.** The order in
  which rules appear in the document has no bearing on which rule wins. Two
  policies with the same rules in different orders must decide identically.
- **Path conditions are structural.** A condition on a path describes a
  position in the filesystem or cgroup tree, not a string prefix.
- **Cache soundness.** A cache is an optimization over evaluation, never a
  separate decision procedure. If a cached decision could differ from what
  evaluation would produce now, it must not be used.
- **Reload is atomic.** A request sees either the old policy or the new one,
  never a half-installed mixture, and never a decision computed under a
  version that has since been replaced.
- **Fail closed.** Anything that prevents the daemon from establishing who the
  peer is results in denial, not in a default grant.

## Testing approach

Existing tests cover the ordinary path: one account, one matching rule, no
namespace indirection, a connection that is evaluated once. Fixtures make it
possible to change a process's apparent state between calls, which is how the
long-connection scenarios are represented.

The baseline suite is expected to stay green. New behavior should be driven by
the rules in `peer-authz.md`, and scenario runs should be used to confirm that
a decision matches the document for the situation being described.
