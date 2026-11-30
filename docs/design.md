# Design notes — segseal-jose-intake

This note records how the intake layer is put together and what each part is
responsible for. It describes intended behaviour. The normative rules live in
`docs/jwe-profile.md`; this document explains the shape of the layer and the
reasoning behind the module boundaries.

## Why a separate intake layer

The partner's tokens pass through several systems before any business code sees
them. The intake layer is the single place where a token is accepted or
rejected, so business code can be written against a narrow contract: if `open()`
returned, the claims were authenticated under an in-profile header, using the
key selected by the token's own `kid`.

That contract has two halves, and they are separate concerns:

- **Authentication** — the tag proves the bytes were produced by a holder of
  the selected key. This is the AAD rule plus the AES-256-GCM open in
  `lib/crypto.js`.
- **Policy** — the token has a shape this layer chooses to accept. This is the
  header rules in `lib/headers.js` together with the profile whitelist.

A token can be authentic and out of policy, or in policy and inauthentic.
Neither half may be skipped, and neither substitutes for the other.

## Module boundaries

```
lib/compact.js   transport: split into segments, encode/decode segments
lib/headers.js   policy: parse and validate the protected header, pick a key
lib/crypto.js    cryptography: AAD, AES-256-GCM open, tag length
lib/intake.js    orchestration: open() and the debug peek()
```

Two boundaries are deliberate:

- The transport module knows nothing about JSON or keys. It is the only module
  that turns segment text into bytes. Everything above it works with bytes or
  parsed structures, never with segment strings, so the canonical-form rule in
  §2.1 is decided in one place.
- The header module knows nothing about decryption. It receives a header and a
  keyring and decides whether the header is acceptable and which key applies.

## Transport

Splitting is structural only: a token either has five segments or it does not,
and the segments are kept verbatim. Nothing trims, normalizes or repairs a
segment.

Decoding is the boundary between text and bytes. The contract §2.1 asks of it is
that an accepted segment is exactly the canonical base64url encoding of the
bytes returned, so re-encoding those bytes reproduces the input character for
character. That is what gives a token a single textual identity: every
downstream system that hashes, caches or compares the token sees the same text.

The transport alphabet admits more spellings than the canonical form. Padding,
the standard alphabet and non-zero trailing bits all describe byte strings that
a canonical spelling already covers. Accepting them gives one token several
textual forms, so decoding has to answer two questions — do these bytes exist,
and is this the one text that may express them — and accept a segment only when
both answers are yes.

Encoding is the inverse for canonical input and is used by tooling that mints
tokens.

## Header policy

Parsing produces two things that are not interchangeable: the header value and
the bytes of the segment it came from. Policy rules read the value. The
authentication rule in §4.2 reads the bytes. Keeping both is the difference
between "we authenticated what we parsed" and "we authenticated what the sender
sent".

The profile whitelist is one statement: this layer accepts `dir` + `A256GCM`
and nothing else. It is expressed once and consulted as a whole by every path
that decides a token is acceptable. Two paths that each check a different
subset of the whitelist do not implement one profile; they implement two
profiles that drift apart.

`crit` has three independent obligations under §3.4: the value is an array of
strings, each name is one the layer implements, and each name is actually
carried in the header. Satisfying one says nothing about the others. The
presence obligation is the least obvious: a name can be perfectly well known
to the layer and still absent from the header, in which case the token cannot
be evaluated the way its sender asked for.

The keyring is keyed by the complete `kid` string (§4.1). Namespace and local
id together identify a key; neither alone does. Two keys that share a local id
in different namespaces are unrelated, and the lookup uses the `kid` as the
token carries it.

## Cryptography

The AAD is taken from the protected header, and the tag is computed over those
bytes. A JSON header has many valid spellings: key order, insignificant
whitespace and escapes all produce different bytes for the same value. Only the
bytes that actually travelled can be the authenticated data, so the AAD has to
be the segment's own bytes before parsing.

Decryption fixes the IV and tag lengths before touching the cipher (§4.3), uses
the selected key directly (`dir`, §4.4), and reports a tag mismatch as a hard
rejection.

## Orchestration

`open()` is the production path. In order, it:

1. splits the token;
2. rejects a non-empty encrypted key segment;
3. parses the protected header;
4. validates the header against the whole profile;
5. selects the key by `kid`;
6. decodes the IV, ciphertext and tag;
7. decrypts, authenticating the protected segment's bytes;
8. parses the claims, rejecting a document that repeats a name.

Parsing and validation are separate steps: parsing answers "what did the sender
claim", and validation answers "is that claim acceptable".

Validation runs before key selection on purpose. Key selection is observable —
it changes which key is tried and which error is reported — and a token that is
outside the profile is rejected for that reason, before any key material is
consulted.

`peek()` is a debugging aid. It parses and validates the header without
decrypting, so an operator can answer "what header did the partner send"
without a key. It is not an acceptance decision; `open()` is the path that
decides whether a token may be used, and it must reach the same verdict about
the profile that `peek()` would.

## Claims and duplicate names

The plaintext is a JSON object, and §6.3 requires that no name repeat in it. A
repeated name means the document asserts two values for one claim: the sender
and the receiver can disagree about which value was authenticated depending on
which occurrence each keeps, and the caller has no way to tell that a choice
was made. Such an object is not a claims document the layer can hand
downstream, and the token is rejected whole.

The rule covers the claims object and every object nested inside it. Arrays may
repeat values; objects may not repeat names.

## Testing approach

The suite covers the happy path and the checks that hold for every token: five
segments, direct encryption, the profile mode, a known `kid`, the IV and tag
lengths, tag verification, and a decodable claims object. Tokens in the suite
are minted with the helpers in `tools/token-fixtures.js`, which produce the
protected text once and use those same bytes for both the segment and the AAD.

Tokens that a well formed sender would never emit — a differently spelled
segment, a header with unusual formatting, a `crit` list that does not match
the header, a `kid` from another namespace, an algorithm outside the profile,
a claims document with a repeated name — are not represented in the fixtures,
because the fixtures only model conforming input. Exercising those rules means
building the token by hand, byte for byte, so that it differs from a good
token in exactly one respect.

## Error reporting

Errors are thrown as `Error` with a code prefix from §6.2. The code is the
stable part; the message is for logs. Rejections never carry partial claims, so
a caller that catches an error knows it has nothing to hand downstream.
