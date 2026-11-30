# Audit records

Every registration, assertion and administrative action emits exactly one audit
record. Audit records are written even when the operation is rejected.

## 5.1 Fields

An audit record carries:

- `action` — one of `register`, `authenticate`, `delete`, `suspend`;
- `rp_id` — the tenant's relying-party identifier;
- `credential_id` — the first 8 characters of the credential id (and nothing
  beyond them);
- `reason` — the machine-readable outcome code (`ok`, `origin_rejected`,
  `rp_mismatch`, `unknown_tenant`, `unknown_credential`, `uv_required`,
  `counter_invalid`, `counter_regression`, `counter_replay`, `suspended`,
  `signature_invalid`, `flags_inconsistent`, `duplicate`, `invalid`,
  `tombstoned`, `deleted`);
- `detail` — an optional short, non-sensitive annotation.

## 5.2 Redaction

The audit log is readable by operators who are not authorised to see user
material. It must not contain:

- the `user_handle` in any form, raw or encoded;
- the public key bytes, raw or base64-encoded;
- the signature, the authenticator data, or the client data JSON;
- any private key material.

Allowing an arbitrary mapping into `detail` is how these values leak; the record
must accept only the fields listed in §5.1 and reduce `credential_id` to its
8-character prefix. A redaction that only applies to some call sites is not
sufficient: the leak must be impossible at the record boundary.

## 5.3 Retention

Audit records are append-only. They are never updated or deleted by the service.
Redaction happens at construction, before the record is persisted or emitted.
