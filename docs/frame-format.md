# Frame format

Status: normative. This document is the source of truth for the wire format
accepted by typethaw. Where this document and any implementation disagree, the
document wins.

typethaw sits between the internal event bus and the downstream record store.
Upstream services emit a stream of binary frames; typethaw reads each frame,
dispatches it on its type tag, decodes the payload into a `Record`, and hands
the record to the store.

## 1. Stream layout

A stream is a concatenation of frames with no separators or padding. Each frame
has the following layout:

```
+----------------------+---------------------+---------------------------+
| payload length       | type tag            | payload                   |
| (varint, see §3)     | (varint length +    | (exactly `length` bytes)  |
|                      |  that many bytes)   |                           |
+----------------------+---------------------+---------------------------+
```

The length prefix counts every byte after itself: the type-tag length prefix,
the type-tag bytes, and the payload. It does not include the bytes of the
length prefix itself. Frames are read back to back until the stream is
exhausted.

An empty stream is valid and decodes to zero frames.

## 2. Type tag

The type tag selects the codec used to interpret the payload. Tags are opaque
byte strings and participate in codec lookup exactly as they appear on the
wire; see §7.2 for the lookup and registration rules.

A frame whose type tag has no registered codec is rejected during intake with a
`CodecNotFound` error. Intake must not consume or decode the payload of a frame
whose tag it cannot resolve.

## 3. Varint encoding

All integers in the frame header are unsigned, little-endian, base-128 varints.

### 3.1 Canonical encoding

A varint is a sequence of bytes. Each byte carries seven payload bits in its low
bits and a continuation flag in its high bit. The continuation flag is set on
every byte except the last. The decoded value is the concatenation of the
seven-bit groups, least significant group first.

Two rules are part of the format, not merely of the encoder:

* **At most ten bytes.** An unsigned 64-bit integer never needs more than ten
  bytes. A varint whose encoding is longer than ten bytes is malformed.
* **Shortest encoding required.** Among the encodings of a given value, only
  the one with the fewest bytes is well formed. Any encoding with a redundant
  high zero group (a final byte of `0x00`, or any continuation that adds a
  zero group beyond the last set bit) is malformed, even if the mathematical
  value fits in 64 bits.

A decoder must reject a malformed varint. In particular it must not silently
accept a ten-byte-or-longer run, and it must not accept two different byte
strings as the same value. The wire form of a value is unique, so any downstream
component that keys on raw frame or header bytes (deduplication, caching,
signatures) can rely on that uniqueness.

### 3.2 Value range

Values are unsigned 64-bit. The tenth byte may only contribute the low bit of
its seven-bit group; a tenth byte whose remaining payload bits are set encodes
a value outside the 64-bit range and is malformed.

## 4. Record payload

Unless a codec says otherwise, a payload is a record encoded as a sequence of
fields:

```
record := field*
field  := field-id (varint) kind (varint) body
```

`field-id` is an unsigned 64-bit integer that is unique within its record. The
`kind` selects the body encoding. Kinds `0` through `3` are the core kinds and
every decoder supports them. Kind `4` is optional: a decoder that does not
implement it rejects any frame containing it with `PayloadError` rather than
skipping the field. No kind's body may be guessed at from context.

| kind | body |
|---|---|
| `0` | varint value, encoded per §3 |
| `1` | length-prefixed byte string: varint length, then that many bytes |
| `2` | nested record: fields until an end marker |
| `3` | compressed block: varint uncompressed length, varint compressed length, then that many zlib-compressed bytes |
| `4` | fixed-width 64-bit little-endian integer, exactly eight bytes |

A nested record (kind `2`) is terminated by a field whose id and kind are both
zero; that terminator is not a field of the child record.

The compressed block's decompressed contents are themselves a record, decoded
with the same rules. The `uncompressed length` in its header is advisory for
buffer sizing and must not be trusted for allocation beyond the applicable
limits.

## 5. Limits

Limits and their inheritance rules live in `docs/limits.md`. Every limit there
applies to every frame and every nested record, not only to the outermost
frame.

## 6. Errors

Malformed input is rejected with an error; typethaw never returns a partial
record for a malformed frame. The error classes in `typethaw.errors` are part of
the public contract:

| error | raised when |
|---|---|
| `TruncatedFrame` | the stream ends inside a frame |
| `VarintError` | a varint violates §3 |
| `FrameTooLarge` | a frame exceeds the configured maximum frame size |
| `LimitExceeded` | a depth, element, or decompression-ratio limit is exceeded |
| `CodecNotFound` | no codec is registered for a type tag |
| `PayloadError` | a payload is structurally invalid for its codec |
| `DuplicateCodec` | registration would replace an existing codec |

## 7. Codecs

### 7.1 Registry

Codecs are registered under a tag. The registry is process-global and is
consulted for every frame. Registration happens during process startup and from
plugins; it is not part of the per-frame hot path.

### 7.2 Tags and precedence

Tags are byte strings and are **case sensitive**. `trusted`, `Trusted`, and
`TRUSTED` are three distinct tags; registering or resolving one must never
affect another.

Built-in codecs are registered when the package is imported. A built-in codec
**may not be replaced**: an attempt to register a tag already owned by a
built-in codec is rejected. Registration of a new, non-built-in tag that
collides with an existing non-built-in tag follows the same rule — see
`docs/limits.md` §7.2 for the exact precedence clause.

## 8. Versioning

The wire format is additive. New field kinds may be introduced; a decoder that
does not recognise a kind rejects the frame with `PayloadError` rather than
skipping it.
