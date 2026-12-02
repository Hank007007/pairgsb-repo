# Elevgate Design Notes

This note explains how the service is meant to be understood. It is descriptive,
not prescriptive: the normative rules live in
[`grant-lifecycle.md`](grant-lifecycle.md) and that document wins any
disagreement. Nothing here specifies an implementation.

## Purpose

Elevgate answers one question at the moment it matters: *may this person perform
this action, right now, under this grant?* Everything else — the request, the
approval, the issuance — exists to make that question answerable from state that
is current at the instant it is asked.

A grant is deliberately short-lived and narrow. It is not a role assignment; it
is a decision with a start, an end, and a scope, plus an audit trail explaining
why it exists.

## Components

| Component | Responsibility | Normative anchor |
|---|---|---|
| Directory | Who holds which role, directly or via groups; who delegates to whom; which roles are high risk; which actions each role may grant | §1, §3.1, §3.2 |
| Request | The ask: target role, scope, duration, reason; scope syntax and validity | §2 |
| Approvals | Who is eligible to approve, and whether the recorded approvals meet quorum | §3, §4 |
| Grants | Turning an approved request into a grant with an effective scope and window; revocation | §5, §6 |
| Expiry | Window arithmetic and the in-window test | §5.3 |
| Use | The resource-side enforcement decision | §7 |
| Audit | Append-only record of every transition and decision | §8 |

## The three scope sets

A request carries a requested scope. Each approval may carry a narrowed scope.
The target role carries the set of actions it is able to grant. A grant's
effective scope is the intersection of those three, and never anything else.
Approvals can only narrow; they never widen. This ordering matters: an approver
who narrows a request must see that narrowing reflected in what is issued.

## The window

A grant is usable in a half-open interval in UTC. The interval starts when the
grant takes effect (which may be in the future) and ends a fixed elapsed
duration later. The boundaries are meaningful: the start instant is inside the
window and the end instant is outside it. Local time zones play no part in the
arithmetic.

## Decisions are per-call

The enforcement point asks its question every time. The previous answer is not
evidence for the current one: a grant that was valid a minute ago may since have
expired, been revoked, or lost the directory conditions it depended on. Caching
a decision across calls is therefore outside the contract.

## Directory changes

A role change affecting the beneficiary of a grant, or an approver whose
approval supported it, is a revocation event: the grant stops being usable
immediately, not at its scheduled end, and the audit records why.

## Audit

Every transition is recorded, including denials. Repeated allowed uses are
individually counted, so a reviewer can tell how often a grant was actually
exercised rather than merely issued.

## Failure modes worth thinking about

The two incidents in [`incident-reports.md`](incident-reports.md) illustrate the
general shape: a decision made once and trusted too long. Design changes should
be judged by whether they keep each stage's answer tied to the state at the time
it is evaluated.
