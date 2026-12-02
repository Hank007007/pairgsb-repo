# Elevgate Grant Lifecycle

This document is the normative specification for elevgate, the internal
just-in-time (JIT) privilege elevation service. It describes what the service
must do. It deliberately does not describe how the code is organised or how any
particular function is implemented.

A **grant** is a time-bounded, narrowly scoped authorisation that lets a named
person perform named actions against a named target role. A **resource-side
enforcer** is any system that calls elevgate before performing a privileged
action. The enforcer must never hold a permanent privilege of its own.

The lifecycle is: request -> approval -> issuance -> use -> expiry/revocation ->
audit. Every stage is authoritative; a later stage may narrow what an earlier
stage allowed, but must never widen it.

---

## §1 Terms

- **Requester** — the person asking for elevation.
- **Target role** — the role being elevated into, identified by name.
- **Action / permission** — a concrete capability such as `read` or `write`.
  Scopes are always expressed as sets of actions.
- **Approver** — a person who approves a request.
- **Delegate** — a person who acts on behalf of another person. A requester's
  delegates are recorded with the requester.
- **Grant** — the issued authorisation object with a start, an end, and an
  effective scope.
- **High-risk target** — a target role whose elevation always requires dual
  approval (see §4).
- **Revocation** — invalidation of a grant before its scheduled end. A revoked
  grant is unusable from the moment of revocation, regardless of its window.
- **Role directory** — the store of role definitions, direct role members, and
  group memberships. Groups may contain other groups.

All timestamps in the public contract are UTC. Any timestamp produced by the
service and stored on a request, approval, or grant is UTC. Any timestamp
supplied by a caller is interpreted as UTC.

---

## §2 Request

### §2.1 Scope syntax and validity

A request names exactly one target role, one requested duration, one free-text
reason, and a requested scope.

A scope is written as one or more action words joined by `+`, for example
`read` or `read+write`. Action words are lower-case identifiers matching
`[a-z][a-z0-9_]*`. Whitespace inside a scope is ignored, so `read + write` is
the same scope as `read+write`. An empty scope (no action words), an empty
action word (`read+`), or an action word that does not match the identifier
grammar is an invalid request.

Scope semantics are **set** semantics. `read+write` and `write+read` denote the
same scope. Duplicate actions in a written scope are not an error and do not
change the meaning.

The requested scope must be a subset of the actions that the target role can
grant. A request for an action the target role cannot grant is invalid; it is
not silently trimmed. Invalid requests are rejected when the request is
created, before any approval is considered.

### §2.2 Request identity

Every request has a stable identifier. A request identifies its requester, its
target role, its requested scope, its requested duration, and its reason. The
reason is mandatory and must not be blank.

---

## §3 Approval

### §3.1 Eligibility

Only an **eligible approver** may contribute an approval. A person is eligible
to approve a request if and only if all of the following hold:

1. They are not the requester.
2. They are not a delegate of the requester.
3. They hold the request's target role, either directly or through one or more
   levels of group membership.
4. They are an active member of the directory at the time eligibility is
   evaluated.

Holding a role means: the person is a direct member of the role, or the person
is a member of a group that (possibly through nested groups) is a member of the
role. Nesting depth is not bounded by the specification; expansion must be
transitive, and a membership cycle must not cause a person to be missed or
double-counted.

Eligibility is evaluated against the current directory state. A person who is
eligible now but was not eligible when they submitted, or vice versa, takes the
current answer.

### §3.2 Proxies

If person A names person B as a delegate, B's approvals are, for eligibility
purposes, A's approvals. Concretely, B may not approve a request raised by A.
Delegation is directional: B's own requests may be approved by A unless A is
also B's delegate.

Delegate relationships are part of the directory and are evaluated as of the
moment eligibility is checked.

### §3.3 Quorum

For a normal target role, one eligible approval is sufficient to move the
request to approved.

For a high-risk target role, **two distinct eligible approvers** are required.
"Distinct" means two different humans. Two approval entries submitted by the
same person count as one. An approval entry submitted by the requester (or by
the requester's delegate, per §3.2) never counts toward quorum.

An approval that is not from an eligible approver does not count toward quorum,
even if it is recorded.

### §3.4 Approval scope

An approver may approve a **narrowed** scope: a subset of the requested scope.
An approval may never carry a scope wider than the request; such an approval is
invalid. An approver who approves without stating a scope is treated as
approving the full requested scope.

When several approvals exist, the scope that survives into issuance is the
**intersection** of the approved scopes. Approvals only ever narrow; they never
combine to widen. An intersection that is empty cannot produce a usable grant.

### §3.5 Request state

A request moves through states: open, approved, rejected, cancelled. Only an
approved request may be issued. Once approved, re-evaluating approvals must not
silently change the approved scope without a new decision.

---

## §4 High-risk targets

### §4.1 Dual approval

A target role may be marked high risk in the role directory. Elevation into a
high-risk target requires the quorum described in §3.3. The two approvals must
come from two different eligible approvers. Self-approval and delegate approval
are never counted. This rule exists because a single person must not be able to
grant themselves — or a principal they control — standing access to a
high-risk target.

### §4.2 Applies at issuance

The dual-approval requirement is checked against the approvals that exist for
the request. Duplicate entries do not substitute for a second person. A request
that has only one distinct eligible approver remains unapproved no matter how
many approval records it carries.

---

## §5 Issuance and validity window

### §5.1 What issuance produces

Issuing an approved request produces a grant carrying: the grant identifier, the
request identifier, the beneficiary (the requester), the target role, the
effective scope, the start instant, and the end instant.

### §5.2 Effective scope

The effective scope of a grant is the intersection of three sets:

1. the scope the requester asked for;
2. the scope the approvers approved (all approvals intersected, per §3.4);
3. the actions the target role is allowed to grant.

A grant's effective scope is therefore never wider than any of those three. If
any of them is empty, or their intersection is empty, no usable grant is
produced. An approver narrowing a request must actually narrow the grant.

### §5.3 Window

The validity window is derived from the grant's **start instant** and the
requested duration:

- `end = start + duration`, using exact elapsed time (seconds), not calendar
  days or any approximation.
- The duration is the duration the request asked for. Fractions of a second are
  permitted and must be honoured consistently.
- Windows are computed and compared in UTC only. A deployment in a non-UTC
  local timezone must not shift the window.
- A grant may be issued with a start instant in the future. A grant is usable
  only at instants `t` with `start <= t < end`. Before `start` the grant is not
  yet usable; at or after `end` it is expired. The boundaries are half-open:
  the start instant is inside the window, the end instant is outside it.

The start instant of a grant issued for immediate use is the issuance instant.
For a future-dated grant, the start is the caller-supplied start, interpreted as
UTC. An end instant computed from the duration must be based on the start, never
on the time approval happened or the time the grant was recorded.

---

## §6 Revocation

### §6.1 Explicit revocation

A grant may be revoked explicitly at any time. After revocation the grant is
unusable immediately, before its scheduled end. Revocation is idempotent; a
second revocation of the same grant is not an error and does not create a
second revocation event.

### §6.2 Revocation on directory change

When the requester of a grant, or any approver whose approval contributed to
that grant, changes role — including losing the target role, moving to a
different role, or being removed from the directory — every live grant on which
that person's grant or approval depended must become invalid immediately. This
is not deferred until the next scheduled expiry.

The service must be able to learn about directory changes. A directory change
notification names the person and the roles involved. On such a notification the
affected grants are revoked and a revocation is recorded in the audit log. A
person's role change must not require the resource side to be restarted or to
clear caches by hand.

### §6.3 Scope of dependency

"Depended on" means: the person is the beneficiary of the grant, or the person
is one of the distinct eligible approvers whose approval satisfied quorum for
the request from which the grant was issued. Approvals that did not count toward
quorum do not create a dependency, but revoking on any recorded approver's
change is permitted and safer than missing one.

---

## §7 Use

### §7.1 Re-evaluation on every use

The resource-side enforcement point calls the service before each privileged
action. The service must decide the call **from current state at the time of the
call**:

- the grant exists and is not revoked;
- the current instant is inside the grant's window (§5.3);
- the requested action is inside the grant's effective scope (§5.2);
- the beneficiary still satisfies whatever directory conditions the grant
  depends on (at minimum, the revocation triggers of §6.2 have not fired).

A decision is never cached across calls. The same grant and action queried
twice must be decided twice. If the grant was valid on the first query and has
since expired or been revoked, the second query must deny. A resource-side
restart is not a substitute for re-evaluation.

### §7.2 Deny reasons

Every denial carries a machine-readable reason. The reason must distinguish at
least: unknown grant, revoked grant, not yet valid, expired, action outside
scope, and beneficiary no longer eligible. A denial is a normal outcome and is
always audited (§8).

### §7.3 Granted use

An allowed use returns no error and is audited. Repeated allowed uses of the
same grant are each recorded, and the audit must make the number of uses
observable (see §8.3).

---

## §8 Audit

### §8.1 What is recorded

Every state transition and every enforcement decision is recorded as an audit
event: request created, approval recorded, request approved or rejected, grant
issued, grant used (allowed or denied), grant revoked, and directory-driven
revocation. Events are append-only.

### §8.2 Event contents

Each event carries: a monotonically increasing sequence number, a UTC timestamp,
an event type, the actor (or `system` for directory-driven actions), the grant
or request it concerns where applicable, and a detail payload. The detail
payload includes the deny reason for denied uses, the effective scope for
issuance, and the affected person for revocation.

### §8.3 Counts and deduplication

Allowed uses are counted per use. The audit must be able to report how many
times a given grant was used. Denied uses are recorded too, so that attempts
against expired, revoked, out-of-scope, or unknown grants are visible. Audit
records must not lose events through collision or overwrite: two events that
happen at the same timestamp, or concern the same grant, must both be present
afterwards.

### §8.4 Querying

The audit is queryable by grant, by event type, and in full. Query results are
ordered by sequence number. The count of allowed uses for a grant is
distinguishable from the count of all events concerning it.
