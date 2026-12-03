# Peer authorization rules

This document is normative. It describes how `sockcustody` decides whether a
requesting peer may perform an action. It deliberately says *what* the daemon
must do, not *how* it is coded.

Every request that reaches `/run/sockcustody.sock` is authorized against the
same policy file. Authorization has two halves: determining who the peer is
(the subject), and comparing that subject against the rules for the requested
action (evaluation). Both halves are re-checked on every request, including
requests that arrive on a connection that has been open for a long time.

## 1. Terms

- **Action** — one of `package.install`, `device.open`, `unit.restart`,
  `disk.read`, `disk.write`. Actions are opaque strings; the daemon does not
  interpret them beyond matching the `action` field of a rule.
- **Subject** — the identity of the requesting process: numeric uid and gid,
  supplementary group list, executable path, and cgroup path. The subject is
  always derived from kernel-provided credentials for a specific pid; it is
  never taken from data supplied by the client.
- **Rule** — a single policy entry: an `action`, zero or more subject
  conditions, an `allow`/`deny` effect, and a `priority`.
- **Effective decision** — the allow/deny outcome the daemon acts on after
  considering every applicable rule and the policy default.

## 2. Subject resolution

### 2.1 Namespace mapping and executable identity

The uid and gid reported by `SO_PEERCRED` (or the equivalent) are expressed in
the *peer's* user namespace, not necessarily in the daemon's. Before any rule
is compared, the numeric ids must be translated into the daemon's user
namespace using the peer's own mapping at `/proc/<pid>/uid_map` and
`/proc/<pid>/gid_map`.

- Only the first mapping line whose id range covers the peer-reported id is
  used; the translated id is `outside_id + (reported_id - inside_id)`.
- If the peer has no mapping for its own reported id, the id has no host
  meaning and the request must not be treated as any host uid, especially not
  as host uid 0.
- A process may call `execve` after the connection is established. The
  executable path used for matching must reflect the process image that is
  running at the time the request is authorized, not the image that was
  running when the connection was accepted.
- Likewise, the cgroup path must be read for the process as it exists at
  authorization time.

### 2.2 Primary ids

After mapping, `subject.Uid` and `subject.Gid` are the host-namespace ids.
They are compared literally against rule conditions.

### 2.3 Executable path

The executable path comes from `/proc/<pid>/exe` and is expected to be
absolute and already resolved by the kernel. When the link target carries a
` (deleted)` suffix the suffix is not part of the path. If the target cannot be
read the subject has no executable and exe conditions do not match it.

### 2.4 Supplementary groups

The supplementary group list is the complete list from
`/proc/<pid>/status` (`Groups:` line), translated through the peer's gid map
in the same way as the primary gid. It is not truncated: a process with more
groups than any fixed buffer must have all of them visible to evaluation.

The list is not sticky. A process may add or drop groups (`setgroups`,
`initgroups`, joining a group via a login session). The groups considered at
authorization time must be those the process has at authorization time.

## 3. Evaluation

### 3.1 Rule applicability

A rule applies to a request when its `action` equals the requested action and
every subject condition it declares matches the subject:

- `uid` — exact match on the mapped uid.
- `gid` — exact match on the mapped gid.
- `groups` — matches when the subject's supplementary groups contain at least
  one of the listed gids.
- `exe` — path match per §3.4 against the subject's executable.
- `cgroup` — path match per §3.4 against the subject's cgroup.

A rule with no subject conditions applies to every subject for its action.
Conditions within one rule are conjunctive.

### 3.2 Ordering and specificity

Rules for the same action are not evaluated in file order. They are ranked:

1. Higher `priority` first. A rule with a larger numeric `priority` is
   considered before one with a smaller priority.
2. Among rules of equal priority, a more specific rule is considered before a
   less specific one. Specificity is the number of subject conditions the
   rule declares (a rule with `exe` and `cgroup` is more specific than one
   with only `exe`, which is more specific than one with no conditions).
3. Among rules that tie on both priority and specificity, `deny` is considered
   before `allow`.
4. Remaining ties are broken deterministically so that the same policy and
   subject always produce the same decision.

### 3.3 Default

`default` is `allow` or `deny` and applies only when no rule applies to the
request.

### 3.4 Path matching for exe and cgroup

Path conditions are matched by path *segments*, not by raw string prefix or by
a wildcard that spans separators.

- A pattern is split on `/`; the subject path is split on `/`.
- `*` matches exactly one segment, any content, but never `/`.
- `**` matches zero or more consecutive segments.
- `?` matches a single character within one segment.
- A literal segment matches only an identical segment.
- Both pattern and subject path are normalized before comparison: `.`
  segments are removed, `..` segments remove the preceding segment, duplicate
  separators collapse, and a trailing separator is ignored. Normalization
  happens before any `..` can escape into the pattern's parent.
- Matching is anchored: the whole subject path must be consumed by the whole
  pattern. `/sys/fs/cgroup/app` does not match `/sys/fs/cgroup/app-evil`, and
  `/usr/bin/python3` does not match `/usr/bin/python3.11`.

## 4. Combining rules

### 4.1 Deny precedence

Within one action, a `deny` that ranks at or above an `allow` in the ordering
of §3.2 suppresses that allow. Concretely: after sorting per §3.2, the first
applicable rule decides; because `deny` is ordered ahead of `allow` at equal
priority and specificity, a deny cannot be bypassed by an allow that merely
appears earlier in the file.

A deny never overrides a rule that outranks it by priority or specificity —
an allow with a higher priority is a deliberate exception and stands.

### 4.2 Unknown action

An action with no applicable rules falls through to `default`. Actions are not
restricted to a fixed enumeration by the evaluator.

## 5. Session lifetime and revalidation

### 5.1 Long-lived connections

Clients may keep one connection and issue many requests. Each request is
authorized independently.

### 5.2 TOCTOU and pid reuse

A decision made at connection setup is not valid for later requests:

- The peer may `exec` a different program, or change its groups, between
  requests. Credentials must be re-resolved per request (§2.1, §2.4).
- A pid observed at connection setup may have exited and been reused by an
  unrelated process by the time a later request arrives. The daemon must
  re-resolve against the pid that is actually on the other end of the
  connection at request time, and must not act on a subject captured earlier
  if the current credentials cannot be resolved.
- Requests are authorized against the policy and the credentials that are
  current when the request is handled. A request is never authorized using a
  subject cached from a previous request.

## 6. Decision cache

### 6.1 Purpose

Resolving a subject touches several procfs files per request. A cache may be
used, but only if it cannot return a decision that the evaluation in §3 would
not have produced for the current subject and policy.

### 6.2 Contents

A cached entry is scoped by:

- the policy version (see §6.3),
- the requested action,
- the full subject that was evaluated: mapped uid, mapped gid, the complete
  supplementary group set, executable path, and cgroup path.

Two requests that differ in any of these must not share an entry.

### 6.3 Policy reload

The daemon watches its policy file. A successful reload installs a new policy
and advances a monotonically increasing policy version. Any decision computed
under an older version is invalid the moment the version advances, including
for connections that were already open. A reload that fails validation leaves
the previous policy and version in place.

## 7. Audit

### 7.1 Required fields

Every authorization outcome is recorded with at least: timestamp, action,
mapped uid, mapped gid, supplementary groups, executable, cgroup, the matched
rule identifier (or none), the policy version, and whether the request was
allowed.

### 7.2 Failures

If subject resolution fails (process gone, procfs unreadable, mapping
unusable), the request is denied and the failure is recorded; it is never
turned into an allow.
