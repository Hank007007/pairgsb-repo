# Incident reports

Two production incidents shaped the current specification
(`docs/reconcile.md`). Both were found by a customer, not by monitoring.

## INC-2231 — "the demoted admin could still approve"

**Reported.** A support agent reported that a colleague whose `role=admin`
had been revoked in the operations console could still approve refund requests
for the rest of the morning. The revocation showed as applied in the console,
and logging out and back in fixed it.

**Timeline.**

- 09:12 — ops revokes `role=admin` from user `u-4711` in the console and
  records the expected effect as immediate.
- 09:12–11:40 — `u-4711` continues to approve refunds. Every approval is
  attributed to `u-4711` with the admin role.
- 11:41 — `u-4711` logs out and back in. Approvals stop.

**What we found.** The console write landed in the session record, but the
authorization path kept consulting the label set that had been computed when
the session was first used. Nothing in the request path noticed that the
underlying sources had changed, so the revoked label stayed in the set the
policy saw. In one variant of the issue the reconciliation step did run — but
the result was computed and then dropped on the floor before evaluation, so
the policy was still reading the older set. Separately, tokens that had been
minted before the revocation kept being accepted until their natural expiry,
which widened the window for any client that was holding one.

**Rules added.** Section 2.2 (revocation outranks assertion), section 5.3
(tokens die with the label change), section 6.2 (evaluate on current labels).

## INC-2318 — "two tenants on one session"

**Reported.** After a user switched from the `acme` tenant to the `globex`
tenant, a customer-success export still contained `acme`-scoped rows for that
user. The tenant switcher had shown `globex` the whole time.

**Timeline.**

- The user was granted `tenant:acme` at login and spent the morning in it.
- At 14:02 they switched to `tenant:globex` through the tenant picker.
- From 14:02 onward the session record carried a `tenant:globex` label, but the
  effective set still contained `tenant:acme` as well.
- An export job that filtered "sessions in tenant acme" matched the user and
  produced acme rows.

**What we found.** Tenant labels had been treated as an ordinary ordered
override: each new tenant label was added, but nothing removed the previous
one. A session could therefore accumulate one `tenant:` label per switch, and
downstream consumers that asked "which tenants is this user in?" got a list
instead of a single answer.

**Rule added.** Section 3.1 — exactly one tenant label, and switching replaces
rather than appends.
