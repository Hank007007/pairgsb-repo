# Revocation

A certificate can be revoked before it expires. Revocation is recorded in a
key revocation list (KRL) that bastions load alongside host policy.

## 4.1 KRL entries

Each entry records:

* `ca_key_id` — the key id of the CA that issued the certificate (§2.2),
* `serial` — the certificate serial,
* `revoked_at` — the UTC time the entry was created, as a float epoch.

An entry is created with `Krl.add(ca_key_id, serial, revoked_at=...)`.

## 4.2 Two-level key

The identity of a revoked certificate is the pair `(ca_key_id, serial)`.
Neither component alone is the key.

* `Krl.is_revoked(serial, ca_key_id)` reports whether a certificate is
  revoked. When `ca_key_id` is supplied it must match the entry's CA key id
  as well as the serial.
* A serial revoked under one CA does not revoke the same serial under a
  different CA. If both the staging CA and the production CA have issued a
  certificate with serial `7`, revoking the staging one leaves the production
  one valid.
* `Krl.is_revoked_for(ca_key_id, serial)` is the same lookup with the
  arguments in `(CA, serial)` order.

`ca_key_id` values are compared as strings and `serial` values as integers,
regardless of how they were supplied to `add`.

## 4.3 Entry lifetime

`revoked_at` records when the revocation took effect. `Krl.prune(now,
retention)` drops entries that are older than the retention window measured
from `now`; an entry whose `revoked_at` is newer than `now - retention` is
retained. In particular an entry revoked exactly at the horizon
`now - retention`, or exactly at `now`, is retained, and no entry is ever
dropped merely for being in the past.

## 4.4 Order of evaluation

Revocation is checked **before** principal matching and **before** critical
option checks. A certificate whose `(ca_key_id, serial)` is in the KRL is
refused with the revocation reason, even if its principal is not allowed, its
options fail, or its signature would not verify. The revocation decision does
not depend on the parts of the certificate that later checks inspect.

## 4.5 Staleness

A KRL is a snapshot. A bastion that cannot load or refresh its KRL must not
treat the absence of an entry as proof that the certificate is valid; it
refuses the login and records the failure.
