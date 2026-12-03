# KEK rotation

This document describes how kekcarousel rotates key-encryption keys (KEKs) and
what correctness means for every operation that touches a DEK. It is the
normative reference for the service; the README deliberately does not repeat it.

## 1. Vocabulary

- **DEK** — a data-encryption key. Business services use it directly to encrypt
  and decrypt payloads. A DEK is never given to the metadata store in the clear.
- **KEK** — a key-encryption key. A KEK wraps DEKs. KEKs are versioned and are
  stored in a ring outside the metadata database.
- **Blob** — the ciphertext of a DEK under some KEK version, together with the
  nonce and any associated data needed to reverse the operation.
- **DEK record** — the row in the metadata store: DEK id, wrapped blob, and the
  KEK version that was used to produce that blob.

## 2. Versions

### 2.1 Version lifecycle

A KEK version moves through three states:

| State | Wrap | Unwrap |
|---|---|---|
| `active` | permitted | permitted |
| `retired` | forbidden | permitted (read-only) |
| absent | forbidden | forbidden |

Exactly one version is `active` at any moment. Retired versions stay available
for decryption so that data written before a rotation remains readable; they
must never be used to produce new blobs.

### 2.2 Rotation

Rotation promotes a new version to `active` and demotes the previous active
version to `retired`. Rotation is configuration, not a data operation: it does
not rewrite any record by itself. Rewriting is the rewrap job's responsibility
(section 5).

### 2.3 Decryption follows the record

A blob can only be decrypted by the KEK version that wrapped it. The version to
use for a given blob is the version recorded in that DEK's metadata row, not the
version that happens to be active at the time of the request. The active version
is relevant only when creating a new blob.

## 3. Envelope format

### 3.1 Blob layout

A blob carries, in the clear, the KEK version that produced it. The rest of the
blob is a wrapped DEK. Callers must treat the whole blob as opaque; they pass it
back verbatim to the service.

### 3.2 Associated data

Wrapping binds the blob to its DEK id and to the KEK version that wrapped it.
A blob produced for one DEK and one KEK version must not decrypt under a
different DEK record or under a different KEK version, even when the underlying
key material is otherwise usable.

## 4. Operations

### 4.1 Wrap

`Wrap` produces a new blob for a DEK using the active version and returns that
version to the caller, which records it alongside the blob. Wrapping with a
version that is not active is refused.

> §8.4 restates this prohibition for retired versions and is normative.

### 4.2 AAD binding

The associated data used for wrapping and unwrapping covers the DEK id and the
KEK version id. Both are required. Omitting either one lets a blob from one
(DEK, version) pair be accepted in another context.

### 4.3 Unwrap

`Unwrap` takes the DEK record (which includes the recorded version) and returns
the plaintext DEK. It resolves that recorded version in the ring and rejects the
call if the recorded version is unknown. It must not consult the currently
active version when the record already names a version.

## 5. Rewrap

### 5.1 Pending set

A DEK is pending rewrapping when the version recorded in its metadata row is the
retired version that was active immediately before the current active version —
that is, exactly one generation behind. Records on the current active version
are already current. Records on versions older than one generation, records on
versions that are not in the ring at all, and records whose recorded version is
newer than the active version are not part of the pending set.

The pending set is defined by the record's recorded version, not by whether a
blob happens to differ from some freshly wrapped copy.

### 5.2 Rewrap execution

For each pending DEK, `Rewrap` unwraps it using its recorded version and wraps it
under the active version. Both the wrapped blob and the recorded version in the
metadata row must move together; a record whose blob has been replaced while its
recorded version still names the old KEK is inconsistent.

After a successful pass over the pending set, a second pass over the same
dataset has nothing to do.

### 5.3 Rewrap returns

The result of a rewrap pass reports how many records changed and whether the pass
was a dry run.

## 6. Errors

Calls that would violate this document fail loudly:

- wrapping under a non-active version;
- unwrapping with a version that is not in the ring;
- a blob whose associated data does not match the DEK id and version it is
  presented with.

## 7. Dry run

### 7.1 No writes

A dry run computes what a real pass would do without mutating the metadata
store.

### 7.2 Counting

A dry run reports the number of records a real pass over the same dataset would
change. Records that are not pending must not be counted, even if a fresh wrap
would produce different bytes for them.

## 8. Prohibitions

### 8.1 No plaintext DEK persistence

A plaintext DEK never reaches durable storage.

### 8.2 No cross-version blobs

A blob is tied to one DEK id and one KEK version.

### 8.3 No silent migration

Rotation alone never rewrites records; only the rewrap job does.

### 8.4 No wrapping under retired versions

A retired version is read-only. `Wrap` must refuse it whether the request comes
from a caller or from an internal job.
