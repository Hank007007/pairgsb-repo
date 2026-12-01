"""Parser cache for producer-announced schemas.

Producers announce the schema they wrote with when they connect.  The
registry parses each announced document once, compiles a resolver against
the reader schema, and hands the compiled resolver back for every record of
that stream.
"""

from __future__ import annotations

import json

from .resolve import Resolver
from .schema import parse_schema


class RegistryError(ValueError):
    """Raised when a writer schema cannot be registered."""


def resolver_key(writer_schema, fingerprint):
    """Return the cache key used for resolvers compiled from a writer schema.

    The key combines the type's fullname with a fingerprint of the schema
    document's content, so producers sharing a short name or revising one
    fullname never share a compiled resolver.
    """
    return writer_schema.fullname, fingerprint


def schema_fingerprint(raw):
    """Return a stable textual fingerprint for a raw schema document."""
    if isinstance(raw, (bytes, bytearray)):
        raw = raw.decode("utf-8")
    if isinstance(raw, str):
        document = json.loads(raw)
    else:
        document = raw
    return json.dumps(document, sort_keys=True, separators=(",", ":"))


class SchemaRegistry:
    """Holds parsed schemas and compiled resolvers keyed per writer schema."""

    def __init__(self, reader_schema, max_depth=None):
        if isinstance(reader_schema, str):
            reader_schema = json.loads(reader_schema)
        self.reader_schema = parse_schema(reader_schema)
        self.max_depth = max_depth
        self._schemas = {}
        self._resolvers = {}

    def register(self, writer_schema, resolver=None):
        """Register ``writer_schema`` and return the parsed writer schema."""
        if isinstance(writer_schema, str):
            writer_schema = json.loads(writer_schema)
        fingerprint = schema_fingerprint(writer_schema)
        parsed = self._schemas.get(fingerprint)
        if parsed is None:
            parsed = parse_schema(writer_schema)
            self._schemas[fingerprint] = parsed
        key = resolver_key(parsed, fingerprint)
        if resolver is not None:
            self._resolvers[key] = resolver
        return parsed

    def resolver_for(self, writer_schema):
        """Return a compiled resolver for ``writer_schema``, compiling if new."""
        parsed = self.register(writer_schema)
        fingerprint = schema_fingerprint(writer_schema)
        key = resolver_key(parsed, fingerprint)
        resolver = self._resolvers.get(key)
        if resolver is None:
            resolver = Resolver(
                parsed, self.reader_schema, max_depth=self.max_depth or 64
            )
            self._resolvers[key] = resolver
        return resolver

    def decode(self, writer_schema, data):
        """Decode one record written with ``writer_schema``."""
        return self.resolver_for(writer_schema).decode(data)

    def cached_resolver_keys(self):
        """Return the keys of all compiled resolvers, for diagnostics."""
        return sorted(self._resolvers)
