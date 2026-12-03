# relabel — normative behaviour

This document is the specification. Where the implementation and this text
disagree, this text is correct and the implementation is at fault.

The service is made of four concerns:

- **label sources** — where a session's labels come from
- **reconciliation** — how those sources combine into the effective label set
- **session lifetime** — when a session stops being usable
- **downstream tokens** — what a minted token carries and when it dies

## 1. Vocabulary

**Label.** An opaque string of the form `key=value` (`role=agent`) or a bare
namespaced value (`tenant:acme`). Labels are compared by exact string. A label
may be *asserted* by the identity provider, *granted* by the operations
console, or *revoked* by the operations console.

**Effective label set.** The set returned by reconciliation (section 2). Every
authorization decision, and every token mint, uses this set and nothing else.

**Version.** An integer stored on the session that is incremented on every
mutation of the session's label sources or tenant. It exists so that caches
keyed by session identity can tell "same session, new content" apart from "same
session, same content". A version that does not move on a mutation is a
correctness problem, not a performance one.

## 2. Label sources and reconciliation

### 2.1 Sources

Each session carries three lists:

| source | written by | meaning |
|---|---|---|
| asserted | identity provider at login | labels the IdP claims for this user |
| granted | operations console | labels ops has temporarily added |
| revoked | operations console | labels ops has temporarily suppressed |

The lists are sets. Order within a list carries no meaning, and duplicates are
collapsed.

### 2.2 Precedence

Reconciliation produces the effective set by applying, in this order:

1. start with the asserted labels;
2. remove every label that appears in the revoked list;
3. add every label that appears in the granted list **and is not in the revoked
   list**.

Two consequences are normative and are the ones most often gotten wrong:

- **Revocation beats assertion.** If the IdP asserted `role=admin` and ops has
  revoked `role=admin`, the effective set does **not** contain `role=admin`.
  Removing a label from the granted list is not the same as removing it from
  the effective set; a revoked label must be subtracted from the result no
  matter which source introduced it.
- **A grant cannot resurrect a revoked label.** An entry in the granted list
  that is also in the revoked list is discarded. The revoked list is an explicit
  denial, and an explicit denial wins over a grant.

Labels that appear in neither the granted nor the revoked list pass through from
the asserted list untouched.

### 2.3 Determinism

The effective set must not depend on the order in which the three lists were
populated, nor on how many times reconciliation is run. Running reconciliation
twice on unchanged sources yields the same set.

## 3. Tenancy

### 3.1 Exactly one tenant

A session is always in exactly one tenant. In the effective label set the tenant
is represented as a single `tenant:<name>` label.

- Zero tenant labels is invalid; every session is created with a tenant.
- More than one tenant label is invalid; the effective set must never expose
  two tenants at once.
- Switching tenant **replaces** the tenant label. When a session moves from
  `tenant:acme` to `tenant:globex`, the effective set contains `tenant:globex`
  and not `tenant:acme`. The old tenant label does not linger, and any
  tenant-scoped role label that was granted for the old tenant is not
  reinterpreted as belonging to the new one.

Tenant labels are not ordinary role labels: revocation and grant lists may
carry `tenant:` entries, but the invariant of exactly one tenant label in the
effective set holds regardless.

## 4. Session lifetime

### 4.1 Timestamps

A session records two instants:

- `CreatedAt` — when the session was established by login. Never changes.
- `LastSeenAt` — when the session last carried an authenticated request. Moves
  forward on every accepted request.

### 4.2 The two clocks

There are two independent maximums:

| clock | measured from | value |
|---|---|---|
| idle timeout | `LastSeenAt` | 30 minutes |
| absolute timeout | `CreatedAt` | 12 hours |

### 4.3 Which one applies

Both clocks run continuously and independently. A session is expired as soon as
**either** clock has run out. The idle clock does not reset, extend, or cancel
the absolute clock, and activity does not buy a session more than twelve hours
of total life.

### 4.4 Evaluation

`Expired(now)` answers "may this session still be used for a request arriving at
`now`?" and must:

- compute the idle deadline as `LastSeenAt + idle timeout`, measured from the
  **last activity**, not from creation;
- compute the absolute deadline as `CreatedAt + absolute timeout`, measured from
  **creation**, not from last activity;
- report expired when `now` is at or past **the earlier** of the two deadlines.

An implementation that measures both clocks from the same instant, or that
checks only one of them, is wrong even though it may look plausible for
sessions that are created and used in a single burst.

### 4.5 Ordering with activity

The last-activity timestamp is refreshed only for requests that are admitted. A
request that arrives on an already-expired session is rejected and must not
extend the session.

## 5. Downstream access tokens

### 5.1 Minting

A downstream token is minted from a session. It records the session id, the
user id, and a snapshot of the effective label set as computed at mint time.
The snapshot is the *effective* set (section 2), never a raw source list.

### 5.2 Using a token

A presented token is valid only while it is unexpired and has not been revoked.
Authorization performed on behalf of a token uses the token's snapshot; that is
the point of the snapshot.

### 5.3 Invalidation on label change

When a session's effective labels change — in particular when an operator
changes a role through the console — every downstream token already issued for
that session is invalidated. Tokens minted afterwards reflect the new labels.

"Invalidate" means the token is no longer accepted, immediately, without
waiting for any refresh interval and without requiring the client to present
the token again first. A token that keeps working until its natural expiry
after a role was revoked is a privilege-escalation window and is not acceptable.

### 5.4 Snapshots are immutable

A minted token's snapshot does not change retroactively. Revocation replaces
acceptance; it does not rewrite history.

## 6. Policy evaluation

### 6.1 DSL

A policy is a list of rules:

```
permit(principal, action, resource) when { <condition> };
forbid(principal, action, resource) when { <condition> };
```

A condition is a boolean expression over

- `principal.roles.contains("<label>")` — true when the effective label set
  contains the exact label;
- `principal.tenant == "<name>"` — true when the effective set carries exactly
  that tenant label;
- `action == "<name>"` and `resource == "<name>"`;
- `true` / `false`;
- `&&`, `||`, `!`, parentheses.

### 6.2 The principal

The principal handed to the evaluator is derived from the session's **current**
effective label set at the moment of evaluation. It is not the snapshot carried
on an inbound token, not a value cached by session id, and not the raw asserted
list.

This matters because the operations console can revoke a label between two
requests of the same session. If evaluation reads a cached principal, a revoked
`role=admin` continues to satisfy `permit(...) when { principal.roles.contains("admin") }`
until the cache happens to be rebuilt. The correct behaviour is that the very
next request after a revocation is denied.

### 6.3 Combining rules

- If any `forbid` rule matches, the result is deny, regardless of permits.
- Otherwise, if any `permit` rule matches, the result is allow.
- Otherwise the result is deny.

An unparseable policy is an error, and evaluation must not fall back to allow.

## 7. Request path

A request is admitted only if all of the following hold, in this order:

1. the session exists and is not expired (section 4);
2. the session's effective labels are reconciled from current sources
   (section 2, section 3);
3. the policy evaluates to allow against the current effective labels
   (section 6).

The reconciled set computed at step 2 is the one used at step 3. Recomputing it
and then discarding the result denies nothing but is still wrong: the decision
must be made on freshly reconciled labels.

## 8. Errors

Missing sessions, expired sessions, and parse failures all deny. There is no
"fail open" mode.
