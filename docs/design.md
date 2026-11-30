# Design notes — schemawell-avro-resolve

This note describes how the decode layer is put together and what each part
is responsible for.  The behavioural contract itself lives in
[`avro-resolution.md`](avro-resolution.md); this document only explains the
shape of the code.

## Purpose

A producer publishes binary records on a message bus.  It announces the
schema it encoded with (the *writer schema*) when it registers.  A consumer
registers the schema it wants to work with (the *reader schema*).  The
library in `src/avrores` turns the bytes into values that match the reader
schema, absorbing field additions and removals, promotions, unions, aliases
and logical types on the way.

## Module layout

```
src/avrores/
  schema.py    schema document -> Schema graph
  decode.py    primitive binary primitives + writer-side decoder
  logical.py   logical type <-> Python value conversions
  resolve.py   writer/reader alignment, compiled plans, record decoding
  registry.py  per-producer parsed schemas and compiled resolver cache
```

### `schema.py`

Defines the `Schema` and `Field` nodes and parses JSON-form schemas into a
graph.  Named types are interned by fullname while a document is parsed, so
a recursive reference points at the declaration being built, and the graph
stays acyclic by object identity.  Parsing also validates the parts of a
document that are unambiguously structural: union non-emptiness, enum symbol
uniqueness, decimal annotations, alias shape.

### `decode.py`

Implements the Avro binary encoding itself — zig-zag variable-length
integers, length-prefixed bytes and strings, floats, booleans, fixed data —
and a `RawDecoder` that walks a schema graph and returns plain Python
values.  Collections and unions are framed here.  `decode()` is the public
convenience entry point for decoding a payload against a single schema.

### `logical.py`

Converts the primitive representation of an annotated value into the
Python value a reader expects: days to `date`, milliseconds/microseconds to
`time` and `datetime`, a byte string to `Decimal`.  It also provides the
inverse encoding for decimals, used when producing test payloads and when a
producer mirrors this representation.

### `resolve.py`

Compares a writer schema to a reader schema and compiles a *plan tree*: one
small object per schema node that knows how to consume bytes.  Plans are
built once per schema pair and executed per record.  This module owns

- primitive compatibility and promotion;
- union branch selection, on both the writer and reader side;
- record field alignment, including field aliases and defaults;
- enum symbol mapping;
- array/map recursion;
- the public `Resolver` and `decode_record` entry points;
- the resolution errors described in the specification.

### `registry.py`

Holds one parsed writer schema and one compiled resolver per announced
producer schema.  The cache is keyed so that two distinct schemas can never
share an entry.  `SchemaRegistry.decode(writer_schema, data)` is the call a
consumer makes per message.

## Data flow

```
payload bytes
   |
   v
SchemaRegistry.resolver_for(writer_schema)
   |  parse (cached) + compile (cached)
   v
Resolver.decode(payload)
   |
   v
decode_record -> plan tree -> RawDecoder for primitive reads -> resolved value
```

Resolution is a compile-time activity: if a writer/reader pair cannot be
resolved, that is discovered when the resolver is built, not while a record
is being read.  Exceptions that depend on the payload (an unaccepted union
branch, an out-of-range index, malformed bytes, an over-deep document) are
raised while decoding.

## Plan tree

Each node of the plan tree implements a single `decode(stream, decoder,
depth)` operation.  The plan tree mirrors the *writer* structure, because
that is what determines the bytes consumed; reader structure influences what
each node does with the value.

- A primitive/fixed leaf reads with the writer schema and applies promotion.
- A record node holds an ordered list of field steps: read-and-resolve,
  read-and-discard, or supply-a-default.
- A writer-union node reads an index and delegates to the plan compiled for
  that writer branch.
- Array and map nodes loop over blocks and delegate to their item/value plan.
- An enum node maps the writer symbol to the reader symbol.

Recursive schemas produce a cyclic plan: a record node is inserted into the
plan-build context before its fields are compiled, so a self-reference
resolves to the node already under construction.  Depth is carried through
`decode(..., depth)` on every plan node and handed to the decoder that the
plan uses for primitive reads.

## Caching

`SchemaRegistry` keeps two levels: parsed writer schemas keyed by a content
fingerprint, and compiled resolvers keyed by an identity derived from the
writer schema.

## Error surface

Three exception types, all `ValueError` subclasses so callers can catch
broadly if they choose:

- `SchemaError` — the schema document is not valid.
- `DecodeError` — the payload is malformed or exceeds an encoding limit.
- `ResolutionError` — the writer and reader schemas do not compose, for this
  record.

## Testing

The `tests` directory exercises the normal path end to end: primitives,
record evolution with added and removed fields, promotions, unions, aliases
in a single namespace, logical types, and the registry cache.  It builds
payloads with small encoders rather than checking in binary fixtures.
