# Incident Reports

Two production incidents shaped the current elevation policy. They are kept here
so that reviewers understand why the requirements in `grant-lifecycle.md` are
worded the way they are. Neither report prescribes an implementation.

---

## INC-1042 — Single-person approval of a high-risk elevation

**Severity:** high
**Status:** closed

### Summary

An engineer raised an elevation request against a high-risk production
database role. The request was approved, and a temporary grant was issued. On
review the approval trail showed a single human on both sides: the requester had
also submitted an approval on their own request, and the request was treated as
having satisfied the dual-approval rule.

### What was observed

- The request carried two approval records, but both were entered by the
  requester's own account.
- No second, independent approver ever looked at the request.
- The grant was issued for the full requested scope and was used against the
  production database before the next business day.

### Impact

A high-risk target was reachable for a full working day on the strength of one
person's decision. No third party saw the elevation before it was exercised.

### Follow-up expectations

- The number of approvals on a request must not be mistaken for the number of
  distinct eligible approvers.
- An approval entered by the requester, or by someone acting on the requester's
  behalf, is not an approval for the purposes of the dual-approval rule.
- The approver must actually hold the target role. A record of approval from a
  person without the role is not an approval.

---

## INC-1057 — Temporary grant outlived the beneficiary's transfer

**Severity:** high
**Status:** closed

### Summary

A temporary grant was issued to an on-call engineer for a production namespace.
Two days later the engineer transferred to a different team and lost the target
role. The grant remained usable until its scheduled expiry, several days later.

### What was observed

- The directory change was applied to the role store on the day of the transfer.
- The resource side continued to permit the actions covered by the grant.
- An enforcement query made after the transfer returned the same answer as one
  made before it, until the grant's window ran out on its own.
- No revocation event appeared in the audit log for the transfer.

### Impact

A person without the target role retained access to a production namespace for
the remainder of the grant's life. The transfer was not treated as an event that
mattered to already-issued grants.

### Follow-up expectations

- A role change affecting the beneficiary of a grant, or an approver who
  supported it, must invalidate the grant immediately rather than at expiry.
- Enforcement decisions must be made from current state. A previous decision is
  not evidence for the current one.
- The invalidation must leave a trace in the audit log, so that a later review
  can tell why the grant stopped being usable.

---

## Cross-cutting observations

Both incidents share a theme: a decision was made once, early, and then trusted
for the rest of the grant's life. The policy now treats each stage of the
lifecycle as authoritative only for the moment it is evaluated, and treats
enforcement as a fresh question every time it is asked.
