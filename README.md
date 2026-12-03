# slotmantle

Key-slot management for encrypted backup archives.

An archive is encrypted under a master key. The master key does not travel
inside the archive; instead it is wrapped by several **key slots** (KMS,
passphrase, recovery recipient) and those slots are stored in a **manifest**.
A restore walks the manifest's slots, recovers the master key and decrypts
the archive. Adding a slot, changing a passphrase or rotating a KMS key
rewrites the manifest, so one archive can have several manifest versions.

## Layout

```
slotmantle/
  kms.py                 KMS and recovery adapter interfaces, in-memory fakes
  storage.py             archive store interface, in-memory fake
  slotfmt/
    manifest.py          manifest read/write and digest
    slots.py             slot parsing, de-duplication, unwrap ordering
    passphrase.py        scrypt derivation for passphrase slots
    keywrap.py           master-key shape and key wrapping primitive
    schema.py            builders for manifests and slots
  restore/
    unwrap.py            try slots and recover the master key
    runner.py            restore orchestration and master-key cache use
    cache.py             cache entries and invalidation
tests/                   pytest suite
docs/
  slot-model.md          manifest and slot requirements
  restore-runbook.md     restore procedure requirements
```

## Running

```
python -m pytest -q -p no:cacheprovider
```

A self-contained demonstration of the whole path (no external services):

```
python -m slotmantle demo
```

It builds a fake KMS and archive store, writes a manifest, restores the
archive and prints whether the bytes came back intact.

## Requirements

Python 3.10+, standard library only.

## Design documents

- [`docs/slot-model.md`](docs/slot-model.md) — manifest shape, slot semantics,
  derivation parameters, key checks and cache identity.
- [`docs/restore-runbook.md`](docs/restore-runbook.md) — the restore
  procedure, digest verification and slot ordering.

These documents state required behaviour. They deliberately contain no code.
