# schemawell-avro-resolve

Decode-side schema resolution for Avro records on a message bus.

A producer announces the schema it encoded its records with.  A consumer
registers the schema it wants to read.  This library consumes the payload
bytes and produces values shaped by the reader schema, absorbing schema
evolution on the way.

## Layout

```
src/avrores/
  schema.py    JSON schema document -> Schema graph
  decode.py    variable-length integers, primitives, collection framing
  logical.py   decimal / date / time / timestamp conversions
  resolve.py   writer/reader alignment and record decoding
  registry.py  per-producer parsed schemas and compiled resolvers
docs/
  avro-resolution.md  behavioural specification
  design.md           module and data-flow overview
tests/                pytest suite over the normal path
```

## Usage

```python
from avrores import SchemaRegistry

registry = SchemaRegistry(reader_schema_json)
value = registry.decode(writer_schema_json, payload_bytes)
```

## Running the tests

```
python -m pytest -q -p no:cacheprovider
```

The suite needs only pytest; the library itself uses the standard library.
