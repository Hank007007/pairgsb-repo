# Design overview

This document describes the intended behavior and the module responsibilities of
`passreforge`. It states what the system must do; it does not prescribe an
implementation.

Normative details live in:

- [`hash-format.md`](hash-format.md) — stored string layouts, fields, key id;
- [`hash-policy.md`](hash-policy.md) — floor, rotation, upgrade, errors.

## 1. Responsibilities

### 1.1 `passreforge.hashfmt.format`

Owns the serialized representation.

- `parse_hash(value)` turns a stored string into a `Parsed` value. `Parsed` carries
  the algorithm tag, the integer parameter map, the decoded salt and digest, and the
  pepper key id. Both layouts from `hash-format.md` §2 are accepted. A string that
  does not conform is rejected as malformed.
- `serialize(parsed)` renders a `Parsed` value back to the current layout. It uses
  the parameters and key id carried by the `Parsed` value.
- `derive(...)` computes a derived key for a given algorithm, parameters, salt,
  plaintext and pepper secret.
- `matches(...)` compares a candidate digest against a stored digest in constant
  time.

`Parsed` is the contract between the format layer and the login layer: everything
the login layer needs to verify a value — including the key id — must be present on
it. No later layer may have to re-parse the string or infer the pepper version from
configuration.

### 1.2 `passreforge.hashfmt.pepper`

Owns pepper material. A `Keyring` maps key ids to secrets and names a current key
id. Lookup is by key id, as required by `hash-policy.md` §4.2: a named key id
resolves to that key or fails loudly; it is never silently replaced by the current
key. The current key id is what new hashes record.

### 1.3 `passreforge.login.policy`

Owns policy data and the decisions derived from it:

- `target_params` — parameters for new hashes, integer-valued;
- `minimum_params` — the floor, integer-valued, per §3.3;
- `minimum_ok(params)` — whether a parameter map meets the floor;
- defaults for a fresh hashing operation.

Policy values are data. Whether a particular stored value is acceptable or must be
upgraded is a question answered by comparing the parsed integer parameters against
this data numerically (§3.5), never by comparing strings.

### 1.4 `passreforge.login.migrate`

Owns the upgrade decision and the replacement value:

- `needs_rehash(parsed, policy, keyring)` — true when the stored value is below the
  floor, records a non-current key id, or is not in the current layout (§5.1);
- `upgrade(parsed, policy, keyring)` — a current-layout value for the same plaintext
  using current parameters and the current key id (§5.2).

The upgrade decision must be consistent between successive logins: a value that has
just been replaced with current parameters and the current key id does not need
replacement again.

### 1.5 `passreforge.login.verify`

The verification entry point. `verify_password(stored, password, policy, keyring)`
returns an `AuthResult` describing one of the outcomes in `hash-policy.md` §6. It is
responsible for:

1. parsing the stored value (malformed → format-error outcome, §6.2);
2. resolving the pepper through the key id on the parsed value (unresolvable →
   internal-error outcome, §6.3);
3. deriving and comparing in constant time (mismatch → password-mismatch outcome,
   §6.1);
4. on success, reporting whether the record must be upgraded, so that the login
   boundary can perform the single write-back from §5.1.

Errors raised by parsing, keyring resolution or the crypto layer must not be
flattened into a password mismatch: §6.2 and §6.3 require distinct outcomes.

### 1.6 `service.login`

The login adapter. It owns storage:

- it loads the account record, calls the verification entry point, and maps the
  outcome onto the response contract of `hash-policy.md` §6.4;
- on a successful login that requires an upgrade, it writes the new stored value
  back exactly once;
- it maintains the failed-attempt counter, incrementing it only for a password
  mismatch and leaving it unchanged for format and internal errors.

## 2. End-to-end expectations

The following must hold:

1. **Rotation transparency.** A record generated with pepper `v1` continues to
   verify after the keyring's current version moves to `v2`. Verification uses the
   key id recorded in the value, not the current version.
2. **Upgrade replaces the record.** A successful login against a historical record,
   a below-floor record or a record on an older key version leaves storage holding a
   current-layout value with current parameters and the current key id.
3. **One write per login.** The write-back happens once per successful login. The
   next login against the rewritten value performs no write.
4. **Malformed records are not password failures.** A damaged stored value produces a
   server-error-class result, not a rejected-password result, and does not increment
   the failed-attempt counter.
5. **Wrong passwords remain password failures.** A well-formed record with a
   non-matching candidate is a password mismatch and is counted as such.

## 3. Out of scope

- Storage schema and account lookup.
- Rate limiting, lockout policy and session handling beyond the failed-attempt
  counter described in §1.6.
- Pepper generation and custody.
