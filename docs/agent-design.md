# mintmount — agent design notes

These notes describe how the sidecar is expected to behave in production and
why. They are not a specification of the current implementation; where the two
disagree, the notes win.

mintmount runs next to an application that cannot be changed: it has no vault
client, no token refresh loop, no way to reload a file safely beyond "open it
again when it changes". The sidecar's job is to turn short-lived upstream
leases into a stable, plain file that such an application can read.

## 1. Shape of the process

The process owns three things: a configured list of leases, a state directory
on tmpfs, and a template that turns one lease response into one output file.
Startup renders every configured lease once; after that it only does two
things, renews on time and reacts to signals.

A lease is a set of key/value pairs plus the upstream's statement about how
long the values stay valid and whether they can be renewed. The upstream may
answer differently every time it is asked; the sidecar has to treat each
answer as authoritative for the interval that follows.

## 2. Time

Time comes from the process clock, and every deadline is computed from a
response the process actually received. Wall-clock arithmetic is fine because
leases are short; what matters is that the interval is anchored to the moment
the response arrived, not to the moment the process started.

Long renewals dominate the happy path, so the sleep between renewals is
deliberately shorter than the lease itself — the upstream gets a chance to
change its mind while the previous answer is still valid.

## 3. Writing files

### 3.1 The output file is the whole interface

The application does not talk to mintmount; it only opens the file. Anything
that would make a reader see a partial, mixed, or malformed file is a violation
of the contract, because the application has no way to defend against it.

### 3.2 Replacement is atomic

When the content changes, the old file must be replaced by the new one in a
single step. A reader that opens the path either gets the whole previous
version or the whole new version, never a blend, and never an empty or
truncated file. This holds under concurrent polling, under inotify, and when
the process is terminated at an inconvenient moment: whatever the reader finds
at the path must parse.

The same requirement means an error while preparing a replacement leaves the
path alone. The previous version stays readable; the caller is told the update
did not happen. It is never acceptable to remove the old file first and then
discover the new one cannot be produced.

## 4. Leases and renewal

### 4.1 Renewal follows the latest answer

Each response carries its own lease duration. The next renewal is scheduled
from that duration, relative to when the response was processed; an earlier,
longer lease must not keep dictating the cadence after the upstream shortens
it. A response also states whether the lease remains renewable. Once the
upstream says it does not, the sidecar must not keep renewing on the old
schedule — it should respect the new deadline and let the normal expiry path
take over.

### 4.2 A failed renewal is not a new lease

A network error, a 5xx, or a malformed response means the answer we have is
still the last good one. The values already on disk were valid until the
deadline that came with that answer, and they remain valid until then. The
sidecar retries at a reasonable pace, but it does not pretend the failure
extended anything.

### 4.3 Renewing is cheap, reading is not

The application may read the file at any moment, including exactly while a
renewal is in flight. Renewals that produce identical bytes should not churn
the path needlessly; a rewrite is only worth the reader's attention when the
content actually changed.

### 4.4 Expiry removes the credential

A lease that can no longer be renewed and whose deadline has passed has no
valid values left. At that point the file must be gone from disk: not stale,
not empty, not replaced by a placeholder. The application must fail to open it
rather than read something that the upstream no longer stands behind. Removal
is the same kind of operation as replacement — the path ends up in one of two
states, present-with-the-last-good-version or absent, and the process never
observes a half-removed file.

If a renewal fails while the lease is still valid, §4.2 applies and the file
stays; only reaching the deadline turns the failure into an expiry.

## 5. Errors

Errors are part of the control flow, not log noise. A failure to render, to
validate a path, or to install a file is reported to the caller, and the
caller decides whether the process can continue. Startup and shutdown failures
are loud; a transient renewal failure is retried without discarding state.

## 6. Shutdown

### 6.1 Signals

SIGTERM and SIGINT mean "stop soon". The process stops renewing, finishes any
installation it has already begun, and then exits.

### 6.2 Cleanup is driven by the state directory

The set of files to clean up is discovered by scanning the state directory,
not by remembering what this process happened to write. A restart is a normal
event — crash, deploy, OOM kill — and the process that exits after a restart
must still remove the files an earlier incarnation left behind, because those
files contain credentials that are no longer being renewed. Anything in the
state directory that mintmount created is mintmount's to remove.

### 6.3 Temporary files

Partial replacements live in the state directory too, under names that cannot
collide with an output file. They must be cleaned up on the same scan, whether
or not the process that created them is still running.
