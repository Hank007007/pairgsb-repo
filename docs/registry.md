# Credential registry

The registry is the durable record of every passkey a tenant has accepted. It
is the single source of truth for credential identity, discoverability and
lifetime.

## 4.1 Storage shape

Records are stored in a SQLite database with an in-process cache in front of it.
A record holds:

- `rp_id` — the relying-party identifier the credential belongs to, as
  configured for the tenant;
- `credential_id` — the opaque identifier from the authenticator, kept as the
  transmitted string;
- `user_handle` — the opaque user handle the credential was registered for;
- `public_key` — the credential public key bytes, base64-encoded for storage;
- `sign_count` — the last accepted signature counter;
- `discoverable` — whether the credential is a resident (discoverable)
  credential;
- `backup_eligible`, `backup_state` — the backup flags;
- `suspended` — the clone-suspension marker;
- `created_at` — creation timestamp.

## 4.2 Uniqueness

- The primary identity of a record is the pair `(rp_id, credential_id)`. Two
  records may share a `credential_id` when their `rp_id` values differ; they are
  distinct records and each lookup returns only its own record.
- Within one `rp_id`, a `user_handle` may have at most one discoverable
  credential. Registering a second discoverable credential for the same
  `(rp_id, user_handle)` is rejected; the existing record is not overwritten.
- A repeated registration of the same `(rp_id, credential_id)` is rejected as a
  duplicate rather than silently replacing the stored record.

Registrations that violate a uniqueness rule fail with an error and leave the
registry unchanged.

## 4.3 Lookup

`get(rp_id, credential_id)` returns the record whose rp id and credential id
both equal the arguments, or nothing when no such record exists. A record
stored under one rp id is never returned for a lookup under another rp id.
Lookups observe the current state of the store: after an update or a deletion,
the next lookup reflects it. Cached copies must not outlive the state they
represent.

## 4.4 Deletion is a tombstone

Deletion does not physically remove the record. It marks the record deleted and
retains its `(rp_id, credential_id)` identity. After deletion:

- `get(rp_id, credential_id)` returns nothing immediately;
- registering the same `(rp_id, credential_id)` again is rejected, because the
  identifier has already been used and may have been compromised;
- the tombstone remains visible to administrative tooling.

Deleting a record that does not exist is a no-op or an error; it does not create
a tombstone.

## 4.5 Suspension

Suspension is a separate marker from deletion. A suspended record remains
retrievable by `get` (the assertion path needs to see it in order to reject it)
and is rejected by the policy layer. Suspension is set by the counter regression
path (§3.3) and is not cleared by registration or deletion.

## 4.6 No private key material

The registry stores public keys and metadata only. No field may hold a private
key, a seed, a symmetric secret, or any value from which a private key can be
reconstructed. A record whose payload contains such a field is rejected at write
time. The public key is stored base64-encoded so that it can be returned to a
verifier without re-encoding; it is not secret, but it must never be written to
the audit log (§5.2).

## 4.7 Concurrency

The store is accessed from more than one request path. A read-modify-write on a
record (counter update, suspension) must be atomic with respect to other
updates of the same record. The in-process cache may be used to avoid repeated
reads, but it must be invalidated on every write.
