# Limits

Status: normative. These limits and their inheritance rules are part of the
wire contract. Every limit applies at every level of a frame; nothing in this
document is scoped to the outermost record only.

## 1. Configuration

`typethaw.intake.IntakeConfig` carries the run-time limits. Field names and
meaning:

| field | meaning | default |
|---|---|---|
| `max_frame_bytes` | maximum total bytes of a frame, measured as the payload length from the frame header plus the bytes of the header itself | 1_048_576 |
| `max_depth` | maximum record nesting depth | 32 |
| `max_elements` | maximum number of fields across the whole frame | 100_000 |
| `max_decompress_ratio` | maximum ratio of decompressed bytes to compressed bytes in any single compressed block | 100 |

Configuration is read once at intake construction and applies to every frame
processed by that intake.

## 2. Frame size

`max_frame_bytes` bounds the frame as it appears on the wire. It must be
enforced where the frame is read, before the payload is materialised: an
oversized length prefix is rejected without reading that many bytes from the
stream. Enforcing the limit after the bytes have been read is not sufficient,
because the point of the limit is to bound the memory and work spent on a
single frame.

The limit covers the whole frame — length prefix, type tag, and payload — not
just the payload.

## 3. Depth and element accounting

### 3.1 Depth

Depth is the number of enclosing records. The top-level record of a frame is at
depth 1. Each nested record (field kind `2`) and each compressed block that
expands to a record (field kind `3`) adds one level.

Depth is a property of the parse, not of a single record: a record's depth is
its parent's depth plus one. A decoder must track a single depth counter for the
frame and reject as soon as the counter would exceed `max_depth`.

### 3.2 Elements

An element is one field in any record, including nested records reached through
kind `2` and records that result from decompressing a kind `3` block. The
element count is summed over the whole frame, not reset per record. A decoder
must reject as soon as the count would exceed `max_elements`.

### 3.3 Budget object

`typethaw.budget.Budget` is the mutable carrier for depth, element, and
decompression accounting during a parse.

## 4. Decompression

### 4.1 Expansion ratio

For each compressed block (field kind `3`), the ratio of decompressed length to
compressed length is bounded by `max_decompress_ratio`. The check must be made
before the decompressed bytes are decoded into a record, and the block is
rejected if the ratio is exceeded.

### 4.2 Bounded decompression

The decompressor must not be asked to produce more output than the ratio
allows. Where the implementation can bound output during decompression it
should; where it cannot, it must enforce the ratio on the result before
decoding the result as a record.

## 5. Inheritance

### 5.1 One budget per frame

A frame is parsed under exactly one `Budget`. The budget is created at intake
and passed down. A nested record and a decompressed block do not get a fresh
budget, and they do not get a fresh depth counter.

### 5.2 Accounting is cumulative

Depth and element counts observed in a child are the same counts the parent
sees. Concretely:

* a record at depth *d* parses its children at depth *d + 1*;
* every field parsed anywhere in the frame decrements the one element
  allowance shared by the whole frame.

### 5.3 Consumption by children

A child consumes from its parent's remaining allowance. When a child returns,
the parent continues with whatever is left. A child must never be able to parse
more than its parent could have parsed. This applies equally to nested records
and to decompressed blocks: a compressed block is decoded under the budget of
the field that contains it, not under a budget of its own.

### 5.4 Exhaustion

When a budget is exhausted the parse stops with `LimitExceeded`. Exhaustion is
not recoverable within the frame: the frame is rejected as a whole.

## 6. Interaction between limits

The limits are independent. Reaching any one of them rejects the frame. A frame
that is within the size limit may still exceed depth, element, or ratio limits,
and each must be checked on its own.

## 7. Codec registry limits

### 7.1 Built-in codecs

The built-in codecs are `trusted`, `raw`, and `json` (registered under those
exact byte tags). Built-ins are installed at import time.

### 7.2 Precedence

Registration never silently replaces an existing codec. An attempt to register
a tag that is already registered — built-in or not — is rejected with
`DuplicateCodec`. The built-in set cannot be extended or overridden from a
plugin. Resolution of a tag is by exact byte equality; no normalisation of any
kind is applied to the tag before lookup.

## 8. Summary

| limit | scope | checked |
|---|---|---|
| frame bytes | whole frame | at read time, before payload materialisation |
| depth | whole frame, cumulative | on entering each record or decompressed block |
| elements | whole frame, cumulative | on each field |
| decompress ratio | each compressed block | before the block's record is decoded |

Any implementation that checks one of these only at the top level does not
satisfy this document.
