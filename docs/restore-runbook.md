# Restore runbook

This runbook is the authority on the restore procedure. It is written for an
operator and for anyone implementing the restore path; it states required
behaviour, not an implementation.

## 5.1 Preconditions

Before a restore:

- the manifest for the archive version to restore is available;
- the archive payload is present in the archive store under its `archive_id`;
- the operator holds whatever credential the chosen slot needs (KMS access,
  a recovery recipient, or the passphrase).

## 5.2 Verify the manifest before touching anything else

The first step of every restore is to check the manifest digest (§5.1 of the
slot model). This happens before any slot is tried and before any archive
byte is read. A manifest that does not verify is not a manifest this tool
will act on.

Verification is part of the restore entry point itself. It is not something a
caller must remember to request, and it is not skipped because the manifest
"looks fine".

## 5.3 A digest mismatch aborts the restore

When the digest does not match:

- the restore fails;
- no slot is tried;
- no master key is returned to the caller;
- no archive bytes are read or written;
- no cache entry is created or refreshed.

There is no override switch, environment variable or "force" argument that
lets a restore continue past a failed digest. If the manifest is corrupt, the
remedy is to obtain a good copy from a trusted source.

## 5.4 Slot order and passphrase handling

Slots are tried in the order of §3.4 of the slot model:

1. automatic slots — KMS and recovery — in manifest order;
2. passphrase slots in manifest order.

A passphrase slot is never promoted ahead of an automatic slot. Passphrase
slots are only reached once every automatic slot has failed.

Passphrase slots are tried with the passphrase the operator supplied. If the
operator supplied no passphrase, passphrase slots are skipped; an empty
passphrase is never used as a default attempt. Supplying an empty string
explicitly is the only way an empty passphrase is ever tried.

A passphrase slot whose passphrase is wrong results in that slot failing. The
restore then continues with the remaining slots. The bytes produced by a
failed slot are never treated as a master key: every recovered key must pass
the length and marker check in §3.3 of the slot model before use.

## 5.5 Restore outcome

On success the archive is decrypted with the verified master key and written
to the destination. On failure the operator receives an error listing why each
slot failed, and nothing is written.

## 5.6 Re-running a restore after a manifest change

Adding a slot, changing a passphrase or rotating a KMS key rewrites the
manifest. A restore that follows such a change uses the new manifest and the
key it unwraps. The previous manifest's master key is not reused: cached
keys are tied to the manifest digest and slot id (slot model §4.1), so a new
manifest never resolves to an old cache entry.

## 5.7 Logging

Each restore attempt records, per slot, whether it was tried and whether it
failed. Secret material — passphrases, salt bytes, unwrapped keys — is never
logged.
