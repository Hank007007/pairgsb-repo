# Incident reports

Two production incidents are relevant to the peer authorization path. Both are
included here because they describe the environments in which sockcustody
actually runs; they are not design documents. The normative rules live in
`peer-authz.md`.

## INC-2291 — container workload received a host-root action

**Severity:** critical. **Status:** closed.

### Summary

A workload running in an unprivileged container invoked `disk.write` and was
allowed to write the host partition. The workload ran as uid 0 inside its
container. The host policy had no rule naming the container's workload
account; the only rule that applied was a maintenance rule for host root
(uid 0) that allowed `disk.write` with a high priority.

### Timeline

1. The container's user namespace mapped container uid 0 to host uid 100431,
   and container gid 0 to host gid 100431. Nothing else was mapped.
2. The workload connected to the broker and requested `disk.write`.
3. The broker evaluated the request against the peer credentials it had
   obtained from the connection.
4. The policy's host-root rule applied and the request was allowed.

### Findings

- Peer credentials arrive expressed in the requesting process's user
  namespace. They were compared directly against host policy without
  translation, so container uid 0 was indistinguishable from host uid 0.
- The audit log for the request recorded uid 0 but no namespace or mapping
  information, which delayed triage.

### Follow-up

- Policy is expressed exclusively in host-namespace ids.
- Requests from peers whose reported id has no mapping were subsequently
  classified as unresolvable rather than as any host id.

## INC-2307 — access remained after group change

**Severity:** high. **Status:** closed.

### Summary

An operator removed a service account from the `storage-admin` group after a
maintenance window. A long-running management session owned by that account
kept executing `disk.read` and `unit.restart` for another nine hours. The
policy granted those actions to members of `storage-admin` (`groups` condition)
and did not name the account's uid directly.

### Timeline

1. The operator's management tool opened one broker connection shortly after
   the service started and reused it for the duration of a long task.
2. The operator ran `gpasswd -d svc-maint storage-admin` at the end of the
   maintenance window.
3. The management tool continued issuing requests over the same connection.
4. Each request was allowed.

### Findings

- Group membership was only observed when the connection was accepted. The
  supplementary group list did not reflect the change for the lifetime of the
  connection.
- A per-request check existed in the broker but the request path did not
  consult it; requests were answered from a decision computed at setup time.
- Because the group list was also cut to a fixed number of entries, the
  removal was not the only membership change that could have gone unnoticed:
  additional groups beyond that number were never visible to policy at all.

### Follow-up

- Group membership and other subject attributes are evaluated per request.
- Policy grants by group are understood to be revocable at the next request,
  and operational runbooks no longer assume that closing a client is required
  for revocation.
