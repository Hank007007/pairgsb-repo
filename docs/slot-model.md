# Slot model

This document is the authority on how a slotmantle manifest is shaped and how a
slot is interpreted. It describes required behaviour, not a particular
implementation.

## 1. Overview

An archive is encrypted under a single **master key**. The master key never
travels inside the archive. Each copy of it is wrapped by a **key slot**, and
the slots travel in a **manifest**. A restore reads a manifest, tries its slots
in turn, recovers the master key and decrypts the archive.

Several manifests may describe the same archive over time: adding a slot,
changing a passphrase or rotating a KMS key produces a new manifest version.
Each version is self-describing and independently verifiable.

## 2. Manifest and slots

A manifest is a JSON object with these members:

| member | type | meaning |
|---|---|---|
| `archive_id` | string | identifier of the archive the slots belong to |
| `version` | integer | version of this manifest for the archive |
| `created_at` | string | ISO-8601 UTC timestamp |
| `meta` | object, optional | operator notes; carries no key material |
| `slots` | array | one or more slot objects |
| `digest` | string | `sha256:` digest over every other member (see §5.2) |

Each slot object has an `id`, a `type` and a `ciphertext` holding the wrapped
master key. Slot types:

- `kms` — the master key is wrapped by a KMS key named by the slot id.
- `recovery` — the master key is wrapped for a recovery recipient named by the
  slot id.
- `passphrase` — the master key is wrapped under a key derived from a
  passphrase; such a slot additionally carries `salt` and `kdf`.

### 2.1 Preservation of slot fields

A slot must be interpreted from every member it declares. Fields that affect
how the slot is unwrapped — at minimum `id`, `type`, `salt`, `kdf` and
`ciphertext` — must survive manifest loading unchanged. Dropping or rewriting
any of them makes a slot that was written unusable.

### 2.2 Slot ids are unique within a manifest

Slot ids identify a slot for logging, for choosing a slot, and for cache
entries. Two slots with the same id in one manifest are a hard error: loading
such a manifest must fail rather than silently keep one of them. A duplicate
id is never last-writer-wins, and a manifest containing one is never restored.

### 2.3 Passphrase slots carry their derivation parameters

A passphrase slot records the parameters used to derive its wrapping key:

```json
{
  "id": "ops-phrase",
  "type": "passphrase",
  "kdf": {"n": 16384, "r": 8, "p": 1},
  "salt": "<base64>",
  "ciphertext": "<base64>"
}
```

`salt` is base64 over the exact bytes used at wrap time.

### 2.4 Derivation parameters come from the manifest

The scrypt cost parameters for a passphrase slot are the values stored in its
`kdf` member. A default value may be substituted only for a parameter that is
absent from `kdf`; a parameter that is present always wins, including when it
is larger than the default. The same passphrase and salt derived with a
larger `n` must produce a different key.

The salt is the decoded bytes of the slot's `salt` member. If the salt cannot
be decoded, the slot is unusable: derivation must fail and report the slot
as failed. Substituting a fixed or zero salt is not permitted, because it
makes distinct slots derive the same key and hides a corrupt manifest.

### 2.5 Derived key length

Passphrase slots derive a 32-byte wrapping key.

## 3. Unwrapping

Unwrapping is per-slot and independent. A slot either yields the archive's
master key or it fails; failure of one slot says nothing about the others.

### 3.1 KMS and recovery slots

For a `kms` slot the adapter is asked to unwrap the slot's ciphertext under
the key named by the slot id. For a `recovery` slot the recovery adapter is
asked to unwrap for the recipient named by the slot id. An adapter error is a
slot failure.

### 3.2 Passphrase slots

For a `passphrase` slot, the wrapping key is derived per §2.4 and used to
unwrap the ciphertext. A wrong passphrase produces the wrong wrapping key and
therefore a slot failure.

### 3.3 The unwrapped key must be checked

An adapter returning bytes is not proof that the slot worked. Before a slot's
output is accepted as the master key it must satisfy both:

1. **Length** — the master key is exactly 32 bytes.
2. **Marker** — the first four bytes are the fixed master-key marker `SLM1`.

A slot whose output fails either check is a failed slot. The bytes are
discarded and the next slot is tried. They are never returned as a master
key, never written to a cache and never used to decrypt an archive.

### 3.4 Slot ordering for unwrap

Automatic slots (KMS and recovery) are tried before passphrase slots. Within
each group the manifest order is preserved. See §5.4 for the passphrase
rules.

### 3.5 Trying a passphrase slot

A passphrase slot is tried with the passphrase supplied by the caller. When
no passphrase is supplied, the slot is not attempted; an empty passphrase is
not a default. Other slots are still tried.

## 4. Caching unwrapped keys

### 4.1 Cache identity

An in-process cache may hold unwrapped master keys to avoid repeated KMS or
scrypt work. Each entry is identified by all three of:

- the `archive_id`,
- the digest of the manifest the key was obtained from,
- the id of the slot that produced it.

A new manifest for the same archive — anything from a re-wrapped slot to a
changed passphrase — has a different digest and therefore must not read an
entry from an older manifest. When a manifest is superseded, entries for the
archive that no longer correspond to the current manifest are invalidated.

### 4.2 Only verified keys are cached

Only a master key that passed §3.3 is stored. A value that failed the length
or marker check must never enter the cache.

## 5. Verification and restore preconditions

### 5.1 Digest computation

The digest covers every manifest member except `digest` itself, serialised
deterministically (sorted keys, compact separators, UTF-8) and rendered as
`sha256:<hex>`.

### 5.2 Verify before restore

Every restore attempt verifies the manifest digest before any slot is tried
or any archive bytes are read. Writing a manifest and computing its digest
must use the same serialisation, so that a manifest written by slotmantle
always verifies when read back — regardless of how many slots it has or
whether it has a `meta` section.

### 5.3 Abort on mismatch

If the digest does not match, the restore aborts. There is no flag, option or
code path that proceeds with a manifest whose digest failed. Tampering with
any byte of a stored manifest therefore prevents restore.
