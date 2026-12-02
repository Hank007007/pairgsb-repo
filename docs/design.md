# Design notes

This document describes the intended behaviour of typethaw at the level of
responsibility boundaries: which component is responsible for what, and where
each rule from `docs/frame-format.md` and `docs/limits.md` is supposed to take
effect. It deliberately does not prescribe an implementation; it says what must
be true of any implementation.

## Pipeline

```
stream ──► read_frame ──► resolve(tag) ──► codec.decode ──► sink
             │                │                  │
             │                │                  └─ record.parse_record, under one Budget
             │                └─ registry lookup, exact tag bytes
             └─ length prefix, canonical varints, size bound
```

Each arrow is a separate responsibility, and a rule belongs to the earliest
component that can enforce it. A limit that can be checked while reading bytes
belongs in `read_frame`, not in the codec; a limit that needs the record
structure belongs in `parse_record`. Pushing a check to a later stage is not
equivalent to enforcing it, because the earlier stage has already done the work
the limit was meant to bound.

## Framing

`read_frame` is the only component that sees the raw byte stream. It owns:

* **Varint decoding.** Every varint read anywhere — the frame length, the tag
  length, and every integer inside a body — follows the same canonical rule.
  A varint is a sequence of at most ten bytes; the tenth may carry only one
  payload bit; and the encoding must be the shortest one for its value. These
  are properties of the value's wire representation, so the reader rejects
  violations rather than normalising them.
* **Size bounding.** The frame's total wire size is its length prefix plus the
  announced body. That total is compared with the configured maximum before the
  body is read. The reason the comparison happens here is that reading the body
  is exactly the work the limit exists to avoid.
* **Stream position.** One call consumes exactly one frame, leaving the stream
  positioned at the start of the next. `None` signals a clean end.

The uniqueness of canonical varints is a contract with downstream components:
two frames carrying the same value must be byte-identical in their headers, so
byte-keyed deduplication sees one entry per logical frame.

## Records

`parse_record` owns structure, not policy about limits — the limits are read
from the `Budget` it is given. Its responsibilities:

* decode fields until the record's byte range is exhausted or its terminator
  is reached, whichever the record's context calls for;
* for a nested record, continue in the parent's buffer from the position after
  the child header, and resume the parent after the child's terminator;
* for a compressed block, decompress, apply the per-block checks, then decode
  the decompressed bytes as a record of its own;
* account every field against the budget;
* reject unknown kinds and structurally invalid bodies rather than skipping
  them.

Depth is a property of the parse, not of a record object: a child record is
one level deeper than its parent, and that relationship holds for nested
records and decompressed records alike.

## Budget

`Budget` is plain mutable state created once per frame. It records the current
depth, the number of elements consumed so far, and the ratio limit. The key
design property is that there is one instance per frame: every record parsed
during that frame — however it was reached — consults the same instance. A new
`Budget` per nesting level, or per decompressed block, would reset the depth and
element counters, so the totals a frame can consume are not the totals the
limits describe.

`Budget` is also where the decompression-ratio predicate lives, because the
ratio is a property of a single compressed block and the budget already carries
the threshold. Callers supply the compressed and decompressed sizes; the budget
decides. The check is per block and applies to every block at every depth,
before the block's contents are decoded.

## Codecs

`codecs` owns the mapping from tag to decoder.

* The registry is keyed by the exact tag bytes. No case folding, trimming, or
  other normalisation is applied on either side — registration or lookup.
* Built-ins are installed at import and are not replaceable. Registration of a
  tag that exists is an error, uniformly: a plugin cannot shadow a built-in and
  cannot shadow another plugin.
* Resolution fails with `CodecNotFound` before any payload work happens. A
  frame with an unknown tag must not have its payload decoded.

The distinction between "tag is unknown" and "tag is not the built-in you
expected" matters: because tags are case-sensitive, a frame carrying `TRUSTED`
is a different frame from one carrying `trusted`, and the registry must treat
it as such.

## Intake

`Intake` is the composition root. It holds the configuration, creates the
per-frame budget, and drives the loop. Its responsibilities:

* read the configured limits once at construction;
* for each frame, create the single budget for that frame and pass it down;
* resolve the codec and decode;
* deliver to the sink only after a successful decode.

Configuration is not advice: a limit present in `IntakeConfig` must bound the
work it is meant to bound. The frame-size limit is a property of the read path,
since the read path is where the payload bytes would otherwise be materialised;
a limit that is held only at a higher layer has not bounded the read.

## Error contract

Errors are split by cause so callers can react appropriately:

| class | meaning |
|---|---|
| `TruncatedFrame` | the stream ended early |
| `VarintError` | a varint is malformed |
| `FrameTooLarge` | the frame exceeds the configured size |
| `LimitExceeded` | a budget limit was hit |
| `CodecNotFound` | the tag is unknown |
| `PayloadError` | the payload is structurally invalid |
| `DuplicateCodec` | a registration would replace a codec |

A frame that errors is rejected as a whole; no partial record is delivered.
Once a limit is hit, the frame is not retried at a smaller size or shallower
depth within the same call.
