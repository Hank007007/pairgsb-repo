# Hash policy

This document defines the verification policy of `passreforge`: parameter
floors, pepper rotation, upgrade rules and the error contract at the login
boundary. It is the normative reference for `passreforge.login.policy`,
`passreforge.login.migrate`, `passreforge.login.verify` and `service.login`.

## §1 Scope

Verification is the process of checking a candidate password against a stored
value and deciding whether that stored value must be replaced. The policy is
expressed as data — a floor, a target parameter set and a keyring — so that it
can be changed without changing callers.

## §2 Definitions

- **Current parameters**: the parameter set in `policy.target_params`.
- **Floor**: the minimum acceptable parameter set in `policy.minimum_params`.
- **Current key version**: `keyring.current`, the key id used for new hashes.
- **Candidate password**: the plaintext supplied at login.

## §3 Parameters

### §3.1 Parameter names

The scrypt parameter map uses the keys `ln`, `r`, `p`. The historical
`pbkdf2_sha256` parameter map uses the key `iterations`.

### §3.2 Target parameters

`policy.target_params` holds the parameters used for every newly generated
scrypt hash. Values are integers.

### §3.3 Minimum parameters

`policy.minimum_params` holds the floor for each parameter name. A parameter
map is acceptable only if, for every name in the floor, the stored value is
present and is greater than or equal to the floor value. A parameter name that
appears in the stored value but not in the floor imposes no constraint.

### §3.4 Upgrade on weak parameters

A stored value whose parameter map fails the floor check defined in §3.3 is
**below the floor**. A successful verification against a value below the floor
must mark the record for upgrade. Verifying such a value successfully and
leaving it in place is not permitted.

The floor check applies to both layouts. For a historical value the relevant
floor is the `iterations` entry.

### §3.5 Comparison

Parameter comparison is numeric. Stored parameters are integers at every
layer that consumes them; comparison against string-typed configuration is not
a numeric comparison and must not be used to decide acceptance or upgrade.

## §4 Pepper keys

### §4.1 Versioned keyring

Pepper material is held in a keyring: a mapping from key id to secret bytes,
plus a designated current key id. Key ids are opaque strings such as `v1` and
`v2`. Multiple versions remain usable at the same time so that rotation does
not invalidate existing records.

### §4.2 Version resolution

Verification resolves the pepper by the key id recorded in the stored value.
The resolution rules are:

1. If the stored value names a key id, use exactly that key from the keyring.
2. If the stored value names a key id that the keyring does not contain, the
   verification cannot proceed and this is a configuration error, not a
   password mismatch.
3. If no key id is available to the resolution step, this is likewise a
   configuration error.
4. Resolution never silently substitutes the current key for a key id that was
   named in the stored value.

Rotating the pepper means adding a new version to the keyring and making it
current. Existing records continue to resolve through the version they record.

### §4.3 New hashes

Every hash generated after a rotation uses the current key id and records it in
the stored value per `hash-format.md` §2.3.

## §5 Upgrade

### §5.1 Write-back on success

When verification succeeds, the caller must decide whether the stored value
needs replacing. Replacement is required when at least one of the following
holds:

- the stored value is below the floor (§3.4);
- the stored value records a key id other than the current key id (§4.2);
- the stored value is not in the current layout.

When replacement is required, the login flow must write the newly generated
value back to storage exactly once for that successful login. A subsequent
login against the freshly written value must not write again.

### §5.2 Generated replacement

A generated replacement is a current-layout value produced with the current
parameters and the current key id, derived from the same plaintext. Its
parameters therefore satisfy the floor.

## §6 Errors

### §6.1 Password mismatch

A well-formed stored value that does not match the candidate password yields
the password-mismatch outcome. This is the only outcome that counts as a failed
login attempt.

### §6.2 Malformed stored value

A stored value that does not conform to `hash-format.md` is malformed. A
malformed stored value yields a format-error outcome. It is not a password
mismatch, and it must not be counted as a failed login attempt. Authentication
did not take place; the account cannot be verified until the record is
repaired.

### §6.3 Internal and configuration errors

Any unexpected failure during verification — including an unresolvable pepper
key id (§4.2), a missing keyring entry, or an error raised by the underlying
crypto layer — yields an internal-error outcome. Like a format error, it is not
a password mismatch and does not count as a failed login attempt.

### §6.4 Login boundary

The login boundary distinguishes the three outcomes:

| Outcome            | Result reported to the caller        | Failed-attempt counter |
|--------------------|--------------------------------------|------------------------|
| Password mismatch  | authentication rejected              | incremented            |
| Malformed value    | server-side error (HTTP 5xx class)   | unchanged              |
| Internal error     | server-side error (HTTP 5xx class)   | unchanged              |
| Success            | authenticated                        | reset                  |

The distinction is observable: a malformed record must not be reported as a
wrong password, and must not consume the account's failed-attempt budget.
