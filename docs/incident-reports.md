# Incident reports

Two production incidents that motivated the current stack semantics.

## INC-1041 — banned accounts reached the service

**Summary.** A service stack listed `sufficient pam_unix.so` before a
`requisite pam_deny.so` that rejected banned accounts. Banned operators were
authenticated successfully.

**Stack (abridged).**

```
auth sufficient pam_unix.so
auth requisite  pam_deny.so
auth required   pam_env.so
```

**Observed.** For a banned account, the first entry succeeded and evaluation
stopped with SUCCESS. The `requisite` entry that would have denied the
account was never consulted. The account reached the shell.

**Expected.** A `sufficient` success may not produce an overall success
once an earlier entry has failed — and, more importantly for this stack, a
`sufficient` short-circuit must not cause a later `requisite` entry to be
skipped. A `requisite` entry must always be reached unless a prior
`requisite` already aborted, and its failure must fail the whole stack
immediately.

**Reference.** stack-semantics §3.1, §3.3, §7.1.

## INC-1057 — the wrong config was loaded from another directory

**Summary.** The login service loaded a shared fragment through
`@include common/session-defaults`. When the service was started from
`/var/lib/login` instead of `/etc/login`, it read
`/var/lib/login/common/session-defaults` — a stale copy left behind by an
older deployment — instead of `/etc/login/common/session-defaults`.

**Observed.** Session defaults differed between a foreground start
(the operator's shell cwd) and the systemd unit, which ran the service with
a different working directory. In the systemd case, an obsolete rule
granted an extra session group.

**Expected.** An `@include` path is relative to the file that contains the
directive, not to the process working directory. The same stack file must
load the same fragment no matter where the service was started from.

**Reference.** stack-semantics §4.2.

## INC-1063 — mutual `substack` references crashed the interpreter

**Summary.** Two shared stack fragments each referenced the other with
`substack`. Starting a service that included either one terminated the
worker with a recursion error instead of reporting a configuration problem.

**Observed.** `RecursionError` at startup; the service supervisor restarted
the worker in a loop.

**Expected.** A cycle among `include`/`substack`/`@include` references is a
configuration error reported at load time. Nesting beyond 16 substack levels
is likewise a configuration error. Neither condition may be allowed to
exhaust the interpreter stack.

**Reference.** stack-semantics §4.3, §8.

## INC-1071 — session credentials leaked on failure

**Summary.** A session stack opened a keyring module and then failed on a
later entry. The keyring session was never closed, so the credential broker
held the session open until its idle timeout.

**Observed.** Stale sessions accumulated for every failed login attempt.

**Expected.** Every successfully opened session module is closed before the
request returns, in reverse order of opening, even when a later entry
fails. Modules whose `open` failed are not closed.

**Reference.** stack-semantics §5.2, §6.2.
