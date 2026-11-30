"""Writer-schema to reader-schema resolution for Avro-encoded records."""

from .decode import DecodeError, UnionValue, decode
from .decode import encode_bytes, encode_long, encode_string
from .registry import SchemaRegistry, RegistryError, resolver_key, schema_fingerprint
from .resolve import ResolutionError, Resolver, decode_record, match_branch
from .schema import Field, Schema, SchemaError, parse_schema

__all__ = [
    "DecodeError",
    "Field",
    "RegistryError",
    "ResolutionError",
    "Resolver",
    "Schema",
    "SchemaError",
    "SchemaRegistry",
    "UnionValue",
    "decode",
    "decode_record",
    "encode_bytes",
    "encode_long",
    "encode_string",
    "match_branch",
    "parse_schema",
    "resolver_key",
    "schema_fingerprint",
]
