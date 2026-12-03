# Design notes

This is an implementation-design companion to [key-rotation.md](key-rotation.md).
It describes how the pieces fit together and what each of them is responsible
for. The specification stays normative; this document only explains structure.

## Components

```
cmd/kekcarousel        command-line entry point and subcommand wiring
internal/kekring       versioned KEK ring: versions, states, resolve/active
internal/dekwrap       wrapping and unwrapping a DEK under a KEK version
internal/store         DEK metadata records, in-memory
internal/rewrap        background job that migrates records to the active KEK
```

### `internal/kekring`

The ring owns the set of KEK versions and their states. Version ids are integers,
and a version's state is one of active, retired, or unknown. A ring has at most
one active version. `Resolve` looks a version up; `Active` reports the version new
blobs should use. The ring does not decide policy for callers; it answers
questions about versions.

### `internal/dekwrap`

`Wrap` seals a DEK under a chosen version and returns the blob plus the version
that was used. `Unwrap` opens a blob given the DEK record, whose recorded version
selects the KEK. `buildAAD` derives the associated data that ties a blob to its
context. The package is the only place that knows the blob layout.

### `internal/store`

The metadata store keeps DEK records: id, wrapped blob, recorded KEK version, and
creation metadata. `Create` writes a new record. `Get` reads one. `Update` writes
a record back. The store has no knowledge of KEK states; it persists whatever the
caller gives it.

### `internal/rewrap`

The rewrap job bridges the store and the wrapping package. `Run` selects pending
records, and for each one re-wraps it under the current active version and writes
the result back. A dry run performs the same selection and counting but does not
mutate the store.

## Data flow

1. A business caller asks for a new DEK. `Wrap` uses the active KEK version; the
   returned blob and version are stored via `Create`.
2. A business caller asks to use an existing DEK. The record is read via `Get`;
   `Unwrap` uses the version recorded in that record.
3. The operator rotates the ring. The formerly active version becomes retired;
   existing records still name it.
4. The rewrap job runs. It moves records one generation forward and writes both
   the blob and the recorded version.

## Invariants

- A record's recorded version always matches the version that wrapped its blob.
- A blob opens only under the (DEK id, version) pair it was created for.
- Rewrapping a record never changes the DEK plaintext, only how it is stored.
- Running the rewrap job twice over an unchanged dataset changes nothing on the
  second pass.
- Rotation alone never writes to the metadata store.

## Testing strategy

Unit tests exercise the ring, the wrapping package, the store, and the rewrap job
in isolation, plus a small end-to-end pass through the command entry point. The
scenarios focus on a single KEK version: wrap, store, read, unwrap. Rotation
behaviour is covered by the specification and is expected to be validated with
multi-version fixtures.
