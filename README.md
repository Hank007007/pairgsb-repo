# typethaw

typethaw is the intake stage in front of the downstream record store. It reads
binary frames from the internal event bus, dispatches each frame to the codec
registered for its type tag, decodes the payload into a `Record`, and hands the
result to the store.

The wire format is defined in [`docs/frame-format.md`](docs/frame-format.md);
limits and inheritance rules are in [`docs/limits.md`](docs/limits.md). Both are
normative. This README describes how the package is put together and what
behaviour those documents require; it is not a second copy of the spec.

## Layout

| module | responsibility |
|---|---|
| `typethaw/framing.py` | varint decoding and frame extraction from a byte stream |
| `typethaw/record.py` | record parsing, nested records, compressed blocks |
| `typethaw/budget.py` | depth, element, and decompression accounting for one frame |
| `typethaw/codecs.py` | type-tag registry and the built-in codecs |
| `typethaw/intake.py` | configuration, stream driving, and delivery |
| `typethaw/errors.py` | the public error classes |

The pipeline is: `Intake.run` → `framing.read_frame` → `codecs.resolve` →
`codec.decode` → `record.parse_record` → sink.

## Expected behaviour

### Frame reading

`read_frame` returns `(type_tag, payload)` for each frame and `None` at a clean
end of stream. The length prefix covers the tag-length prefix, the tag, and the
payload. A frame is bounded by `IntakeConfig.max_frame_bytes`; the bound is
enforced while reading, before the payload is materialised, so an oversized
frame is rejected without pulling its body off the stream. Truncation,
oversized frames, and malformed varints each raise their own error class.

### Varints

Every integer in the header and in record bodies is an unsigned 64-bit varint.
The encoding is canonical: a decoder accepts only the shortest byte string for
a value and only encodings of at most ten bytes, with the tenth byte limited to
the low bit of its payload group. Because the wire form of a value is unique,
components downstream that key on raw bytes — deduplication, caching,
signatures — see one form per value. Values that violate the encoding are
rejected as `VarintError`.

### Records and budgets

A frame is parsed under exactly one `Budget`. Depth and element counts are
cumulative across the whole frame: the top-level record is at depth 1, every
nested or decompressed record sits one level deeper, and every field anywhere
in the frame draws from the same element allowance. Children consume from the
parent's remaining allowance rather than receiving a fresh one, so a frame
cannot escape the limits by nesting. Exceeding depth, elements, or the
decompression ratio stops the parse with `LimitExceeded`.

### Compression

Each compressed block is checked against `max_decompress_ratio` before its
contents are decoded as a record. This applies to compressed blocks at any
nesting level, including blocks inside a nested record and blocks inside
another decompressed record.

### Codec tags

Type tags are byte strings compared exactly. Case is significant: `trusted`,
`Trusted`, and `TRUSTED` are distinct tags. The built-ins (`trusted`, `raw`,
`json`) are installed at import. Registration never replaces an existing codec,
built-in or otherwise; a collision raises `DuplicateCodec`. Lookup of an
unregistered tag raises `CodecNotFound` before the payload is decoded.

## Usage

```python
import io

from typethaw import Intake, IntakeConfig

intake = Intake(IntakeConfig(max_frame_bytes=1 << 20), sink=store.write)
intake.run(stream)
```

`Intake.decode(stream, max_frame_bytes)` is the lower-level entry point;
`Intake.run` supplies the configured limit.

## Development

```
python -m pytest -q -p no:cacheprovider
```

Only the standard library is used at run time. pytest is the only development
dependency.
