# Envelope encryption design

dekfence encrypts individual fields (column values, JSON members, opaque blobs) for
services that host many tenants in one process. It wraps a data key (DEK) with a
key-encryption key (KEK) held by the key service, and caches unwrapped DEKs in the
process so that steady-state encryption does not call the key service.

This document states what the library is supposed to do. It is the contract the
implementation and its tests are measured against.

## 1. Vocabulary

| Term | Meaning |
|---|---|
| KEK | Key-encryption key. Identified by `kekId`, and has one or more `keyVersion`s. Lives in the key service; the process holds material for it only transiently. |
| DEK | Data-encryption key. Generated per (encryption context, KEK version) and wrapped by the KEK before it is cached. |
| Encryption context | Caller-supplied metadata: `tenant`, `purpose`, and the field name. It is not secret, but it is part of what a ciphertext is bound to. |
| Envelope | The self-describing value returned by `seal()`: a header plus the sealed payload. |
| Active version | The version that new DEKs are wrapped with. Older versions remain readable until they are retired. |

## 2. Encryption context

The encryption context is a flat object with three required string fields:

- `tenant` — the owning tenant. Non-empty.
- `purpose` — what the field is for (for example `billing.card.number`). Non-empty.
- `field` — the field name within that purpose. Non-empty.

Rules:

1. Every entry point that accepts an encryption context — both `seal()` and
   `open()`, directly or over HTTP — rejects a context that is missing any of the
   three fields, has a non-string value, or has an empty/whitespace-only value.
2. The full context, including `tenant`, is bound into the ciphertext. Two
   contexts that differ in any field are different contexts. A payload sealed
   under one context must not authenticate under another, even when the tenant,
   purpose and field are the only things that differ.
3. Binding is symmetric: the same context used to seal must be supplied to open.
   There is no "tenant is implied by the caller" shortcut.
4. The context is canonical before it is bound: key order and insignificant
   formatting must not change the bytes that are authenticated.

## 3. DEK cache

3.1 A cached DEK is identified by the tuple (encryption context, `kekId`,
`keyVersion`). Callers that differ in any component get different DEKs. In
particular, two tenants that use the same purpose and field name must never share
a DEK.

3.2 The cache is process-local and bounded. Entries may be evicted at any time;
an evicted entry is simply re-derived (a fresh DEK is generated and wrapped) on
next use. Eviction must not change the decryption contract.

3.3 Cache entries are keyed by the wrapped key's identity, and unwrapped DEK
material never appears in a cache key, a log line, or an error message.

3.4 Concurrent callers for the same tuple share one in-flight unwrap rather than
performing duplicate key-service work.

## 4. KEK rotation

4.1 `rotateKek(kekId)` moves a KEK to a new active version. A successful rotation
covers all live material that the process is responsible for:

- every DEK currently held in the cache for that KEK is re-wrapped under the new
  version, and its recorded `keyVersion` is updated to match the wrapper that was
  actually used;
- every persisted ciphertext that was wrapped under an older version of that KEK
  is re-wrapped as well, so that it remains decryptable after rotation.

4.2 A rotation is all-or-nothing. If any re-wrap or any storage write fails, the
rotation reports failure and no partially-updated state is left behind for the
next reader to trip over. It is acceptable to report which items could not be
rotated.

4.3 Rotating an unknown KEK, or rotating to a version that the key service will
not accept, is an error, not a no-op.

4.4 Old ciphertexts must remain decryptable across rotation. Decryption resolves
the version recorded in the envelope against the set of versions the key service
still holds for that KEK. A payload sealed before rotation, opened after rotation,
succeeds and reports the version that actually wrapped it.

4.5 Rotation is idempotent in effect: rotating twice yields a KEK on the newest
version, and no envelope ends up claiming a version older than the wrapper it
carries.

## 5. Key service (KMS) interface

5.1 The key service exposes, at minimum:

- `generateDataKey(kekId)` — returns plaintext DEK material plus the DEK wrapped
  under the KEK's active version, together with the `keyVersion` used.
- `unwrap(kekId, keyVersion, wrappedDek)` — returns plaintext DEK material for a
  specific version.
- `wrap(kekId, keyVersion, dek)` — wraps existing DEK material under a specific
  version.

5.2 `unwrap` for a version that does not exist, or for a `kekId` that is not
configured, fails with an error. It does not fall back to the active version.

5.3 The local key store used in tests and in the sample server is a stand-in for
this interface. It is not a security boundary and must not be used in production.

## 6. Ciphertext format and nonces

6.1 The envelope is self-describing. The header carries at least:

- format marker and version of the envelope format;
- `kekId` and `keyVersion` that wrapped the DEK;
- the wrapped DEK;
- the nonce and the algorithm parameters for the payload.

The header values are a pointer for lookup. They are not trusted input.

6.2 Payload encryption uses an AEAD with a 96-bit nonce. Nonces must be unique
for the lifetime of a DEK and unpredictable to anyone who has not seen the DEK
material. A process-local counter does not satisfy this: it repeats across
restarts and can be predicted from outside. Generators must be seeded from a
cryptographic source and must not reuse a value within a DEK, including across
concurrent requests and across process restarts.

6.3 On decryption the envelope header is treated as a lookup hint only:

- the recorded `kekId` must be one the process is currently allowed to use;
- the recorded `keyVersion` must be one the key service holds for that KEK;
- the context supplied by the caller must be validated (§2) and must be the
  context the payload was sealed under; a mismatch must surface as an
  authentication failure, not as a successful open under some other key.

A header field that has been edited — a different `kekId`, a different
`keyVersion`, a different tenant — must cause `open()` to fail.

6.4 The wrapped DEK, the nonce and the AAD are all covered by the payload's
authentication tag. Altering any of them fails authentication. Errors are
reported by category (bad format, unknown key, integrity failure) and must not
include key material.

## 7. HTTP surface

7.1 The service exposes:

| Method | Path | Body |
|---|---|---|
| `POST` | `/v1/seal` | `{ kekId, context, plaintext }` |
| `POST` | `/v1/open` | `{ kekId, context, envelope }` |
| `POST` | `/v1/rotate` | `{ kekId }` |
| `GET` | `/healthz` | — |

7.2 Request bodies are JSON. The context is passed through unchanged to the
library. Validation failures are reported with a 4xx status; failures to
authenticate are reported with a 4xx status and a generic message. A response
never echoes DEK material.

7.3 The HTTP layer is thin: it parses, delegates, and maps error categories to
status codes. Behavioural rules live in the library.

## 8. Error categories

| Category | Meaning |
|---|---|
| `INVALID_CONTEXT` | Encryption context missing or malformed. |
| `KEY_NOT_FOUND` | `kekId` is not configured. |
| `KEY_VERSION_UNAVAILABLE` | Requested version is not held by the key service. |
| `ENVELOPE_FORMAT` | Envelope is structurally invalid. |
| `INTEGRITY_FAILURE` | Ciphertext, header binding, or context does not authenticate. |
| `STORAGE_ERROR` | Persisted ciphertext could not be read or written. |
