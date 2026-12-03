# Stored password-hash format

This document defines the serialized form of a stored password hash. It is the
normative reference for `passreforge.hashfmt.format`.

## §1 Scope

Two layouts are recognized:

- `scrypt` — the current layout, used for every newly generated hash;
- `pbkdf2_sha256` — the historical layout, retained so existing accounts keep
  working.

Both layouts are self-describing: the serialized value contains the algorithm,
the cost parameters and the identifier of the pepper key that was used. No
out-of-band knowledge of the pepper version is required to verify a stored
value.

All fields are separated by `$`. Field values never contain `$`.

## §2 Stored string layout

### §2.1 Fields

#### §2.1.1 Current layout

```
scrypt$<params>$<salt>$<digest>$<key_id>
```

| Position | Field      | Meaning                                                        |
|----------|------------|----------------------------------------------------------------|
| 1        | `scrypt`   | Algorithm tag. Literal.                                        |
| 2        | `<params>` | Cost parameters, written as `<ln>:<r>:<p>`.                    |
| 3        | `<salt>`   | Salt, standard Base64.                                         |
| 4        | `<digest>` | Derived key, standard Base64.                                  |
| 5        | `<key_id>` | Identifier of the pepper key version, e.g. `v1`, `v2`.         |

`<ln>` is the base-2 logarithm of the scrypt cost `N`; the effective cost is
`2**ln`. `<r>` and `<p>` are the scrypt block-size and parallelization
parameters. All three are decimal integers with no leading sign and no
whitespace.

A current layout value has exactly five `$`-separated fields.

#### §2.1.2 Historical layout

```
pbkdf2_sha256$<iterations>$<salt>$<digest_field>
```

| Position | Field             | Meaning                                                     |
|----------|-------------------|-------------------------------------------------------------|
| 1        | `pbkdf2_sha256`   | Algorithm tag. Literal.                                     |
| 2        | `<iterations>`    | PBKDF2-HMAC-SHA256 iteration count, decimal integer.        |
| 3        | `<salt>`          | Salt, standard Base64.                                      |
| 4        | `<digest_field>`  | `<key_id>:<digest>`, see §2.1.3.                            |

A historical layout value has exactly four `$`-separated fields.

#### §2.1.3 The historical digest field

The fourth field of a historical value is a single `$`-free field composed of
two parts separated by one `:`:

```
<key_id>:<digest>
```

`<key_id>` is the pepper key version identifier, using the same alphabet and
semantics as in the current layout. `<digest>` is the PBKDF2 derived key,
standard Base64. Exactly one `:` is present; neither part is empty.

### §2.2 Encoding

- Salts and digests are standard Base64 (RFC 4648 §4) without line breaks.
  Decoders accept the padded form produced by the encoder.
- Parameter and iteration fields are non-negative decimal integers. A parsed
  parameter map uses integer values keyed by name: `ln`, `r`, `p` for the
  current layout and `iterations` for the historical layout.
- Encoders emit fields in exactly the order shown in §2.1. No optional fields,
  no trailing separator.

### §2.3 Key id

The key id is part of the stored value, not of the account record or of any
server-side side table. The following rules hold for both layouts:

1. Parsing must surface the key id exactly as written, unchanged, as a
   first-class field of the parsed result.
2. The key id is carried all the way to verification: the keyring lookup that
   selects the pepper material for a verification uses the key id from the
   stored value.
3. Serialization must write the key id of the pepper key that was actually used
   to produce the digest.
4. The key id is an opaque identifier. It is compared by exact string equality
   and is never interpreted as an ordering or as a number.

A value whose algorithm tag is unknown, whose field count does not match its
layout, whose numeric fields are not valid integers, whose Base64 fields do not
decode, or whose key id is missing or empty, is malformed. See
`hash-policy.md` §6.2 for how malformed stored values are handled at the login
boundary.
