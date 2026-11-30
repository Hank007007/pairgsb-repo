# segseal JWE profile

This document is the normative description of the compact JWE profile that the
segseal partner sends. It describes what a conforming intake layer accepts and
what it must reject. It is a specification, not a guide to any particular
implementation.

The layer is deliberately narrow. A token either satisfies every rule below or
it is rejected as a whole; there is no partial acceptance and no lenient mode.

## 1. Scope

The profile covers exactly one shape of JWE:

- Key management: `dir` (direct use of a shared symmetric key).
- Content encryption: `A256GCM` (AES-256 in GCM mode).
- Serialization: compact.

Tokens using any other algorithm, mode or serialization are out of profile and
must be rejected before any key material is touched.

## 2. Serialization

A compact JWE is a single string made of five segments joined by `.` in this
order:

```
<protected>.<encrypted key>.<iv>.<ciphertext>.<tag>
```

With `dir` the encrypted key segment is present but empty, so a conforming
token looks like `<protected>..<iv>.<ciphertext>.<tag>`.

The protected header is the only header; no unprotected or per-recipient
headers exist in this profile.

### 2.1 Segment encoding

Every segment is base64url as defined by RFC 4648 §5: the alphabet is
`A-Z a-z 0-9 - _`, and **no** `=` padding is present.

Beyond the alphabet, each segment must be the canonical encoding of its bytes:

- The final quantum may only contain the bits actually covered by the decoded
  octets. Unused trailing bits must be zero.
- The number of characters per segment is therefore fixed by its byte length:
  a segment of `n` bytes is exactly `ceil(4n/3)` characters, and the last
  character's unused low-order bits are zero.
- Encoding the decoded bytes again must reproduce the original segment
  character for character.

A token written with `=` padding, with the standard base64 alphabet `+` and
`/`, or with non-zero trailing bits encodes the same bytes in a different way
than the canonical form. Such alternative spellings are rejected: the profile
admits exactly one textual form per token.

The empty encrypted key segment is valid and is the only empty segment the
profile accepts.

## 3. Protected header

The protected header is a JSON object encoded as UTF-8 and carried in the first
segment.

### 3.1 Parsing

The segment is decoded into bytes, those bytes are interpreted as UTF-8, and
the result is parsed as JSON. The parse must produce an object; arrays, strings,
numbers, `null` and `true`/`false` are not headers.

A header that is not valid UTF-8, not valid JSON, or not an object is rejected.

### 3.2 `alg`

`alg` must be the string `"dir"` and must be present.

### 3.3 `enc`

`enc` must be the string `"A256GCM"` and must be present.

### 3.4 `crit`

`crit`, when present, is a non-empty JSON array of header parameter names. Each
entry is a string naming a header parameter that appears in the same protected
header.

The rule has three parts, all of which must hold:

1. **`crit` is an array.** A string, number, object or any other JSON type is
   rejected. In particular a bare string such as `"exp"` is not a one element
   critical list; iterating a string character by character is not a reading
   of this rule.
2. **Every listed extension is understood.** The entry must name a header
   parameter that this layer implements. A name that is not implemented is
   rejected, whether or not it looks familiar.
3. **Every listed extension is present.** The named header parameter must
   appear in the protected header. Listing a parameter that was left out is
   rejected: `crit` asserts that the parameter matters, so its absence means
   the token cannot be evaluated as intended.

Entries must be unique. Duplicate names in `crit` are rejected.

### 3.5 `exp` and `iat`

`exp` and `iat` are the extension parameters this layer recognises, so they may
be listed in `crit` (§3.4). Their values belong to the sender's claims model;
recognising the names does not give them meaning here, and the layer does not
reject a token on the basis of their values.

### 3.6 Other parameters

Parameters not named in `crit` are ignored by the layer but remain covered by
the authentication tag (§4.2). A token may carry them; their semantics belong
to the sender.

### 3.6 Other parameters

Parameters not named in `crit` are ignored by the layer but remain covered by
the authentication tag (§4.2). A token may carry them; their semantics belong
to the sender.

## 4. Key management and content encryption

### 4.1 Key selection

The content encryption key is looked up in a keyring keyed by `kid`.

- `kid` is required and is a non-empty string.
- The keyring is a map whose keys are the complete `kid` strings that appear in
  tokens, namespace included. A `kid` of the form `namespace:local-id` is one
  key; a `kid` with no colon is a different key, in the default partition.
- A lookup uses the `kid` exactly as the token carries it. Two entries that
  share a local id in different namespaces are unrelated keys, and a token
  minted for one namespace must not decrypt under the other.

### 4.2 Additional authenticated data

The AAD is the ASCII encoding of the protected header **as it appears in the
token** — the bytes of the first segment after decoding, before any JSON
parsing.

The header is not re-serialized. JSON permits the same object to be written
with a different key order, with or without insignificant whitespace, or with
different escapes; a partner token that uses any of those forms is
authenticated under the bytes it actually sent. Re-serializing the parsed
header changes the AAD and makes such a token fail to decrypt even though it is
intact and within profile.

Because the AAD is the token's own protected segment, every change to that
segment — including changes to parameters the layer ignores — is detected by
the tag check in §4.3.

### 4.3 Content decryption

`enc` is `A256GCM`:

- The IV segment is 12 octets. Any other length is rejected.
- The tag segment is 16 octets. Any other length is rejected.
- The ciphertext is decrypted with AES-256-GCM using the selected key, the IV,
  the ciphertext, the tag and the AAD from §4.2.
- The authentication tag must verify. A mismatch means the token, the AAD or
  the key is wrong, and the token is rejected.

### 4.4 Direct encryption

With `dir` the encrypted key segment is empty and the selected key is used
directly. A non-empty encrypted key segment is out of profile.

## 5. Claims

### 5.1 Claims document

The plaintext is a UTF-8 JSON object. Arrays and scalar JSON documents are not
claims objects and are rejected.

The claims are returned to the caller unchanged. The layer does not interpret
individual claim names. The `exp` and `iat` header parameters are recognised so
that they may appear in `crit` (§3.4); they are header parameters, and a claim
of the same name inside the claims document is a separate value the layer does
not read.

### 5.2 Namespace of `kid`

`kid` values issued by segseal always carry the `segseal:` namespace prefix in
production. Partner-issued keys use the partner's namespace. The keyring used by
the layer contains the two partitions under their complete `kid` strings, and
§4.1 governs which entry a given `kid` reaches.

## 6. Rejection

### 6.1 Single failure mode

Every rejection throws. Callers distinguish rejections from accepted tokens by
the fact that no claims were returned; the layer does not return a partially
filled result.

### 6.2 Error codes

Errors carry a stable code prefix so that callers can log them without parsing
messages:

| Code | Meaning |
|---|---|
| `INT-001` | not a five segment compact token |
| `INT-002` | segment is not canonical base64url |
| `INT-003` | decrypted claims are not a JSON object |
| `INT-004` | encrypted key segment is not empty |
| `HDR-001` | protected header is not a JSON object |
| `HDR-002` | `alg` or `enc` is outside the profile |
| `HDR-003` | `crit` is malformed, unsupported or names an absent parameter |
| `HDR-004` | `kid` is missing or unknown |
| `CRY-001` | IV or tag has the wrong length |
| `CRY-002` | authentication tag does not verify |

### 6.3 Duplicate claim names

The claims document must not contain the same key twice at any level.

Standard JSON parsers keep the last occurrence of a duplicated key and discard
the earlier ones silently. Accepting such a document means the caller cannot
tell which value was signed, and two different readers can disagree about the
claims while both accept the token. The profile therefore requires the claims
document to be inspected for duplicate names and the whole token rejected if
any are found. This applies to the claims object and to any object nested
inside it; arrays may repeat values, but objects may not repeat names.

## 7. Debug interface

A debug helper may expose the parsed protected header without decrypting the
content. It is not part of the production path and must not be used to decide
whether a token is acceptable: profile validation for acceptance is a property
of the open path, not of the debug path.
