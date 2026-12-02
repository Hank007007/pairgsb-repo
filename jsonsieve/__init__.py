"""jsonsieve -- schema-driven JSON intake.

Public surface:

* :func:`jsonsieve.parse_json` -- token-stream parser, preserving member order;
* :class:`jsonsieve.normalize.Normalizer` -- canonicalises a parsed document;
* :class:`jsonsieve.schema.TenantSchema` -- a tenant's path whitelist;
* :class:`jsonsieve.store.Store` -- persistence of canonical documents;
* :class:`jsonsieve.pipeline.Intake` -- the end-to-end entry point.
"""

from .errors import (
    DuplicateKeyError,
    JsonSieveError,
    LimitExceeded,
    NumberOutOfRange,
    ParseError,
    PrototypeKeyError,
    SchemaError,
)
from .normalize import RESERVED_KEYS, Normalizer, canonical_key, coerce_number
from .parser import ParsedObject, JsonNumber, parse_json
from .pipeline import Intake, IntakeResult
from .schema import TenantSchema, validate
from .store import Record, Store, canonical_json, persistence_identity

__all__ = [
    "DuplicateKeyError",
    "Intake",
    "IntakeResult",
    "JsonNumber",
    "JsonSieveError",
    "LimitExceeded",
    "Normalizer",
    "NumberOutOfRange",
    "ParseError",
    "ParsedObject",
    "PrototypeKeyError",
    "RESERVED_KEYS",
    "Record",
    "SchemaError",
    "Store",
    "TenantSchema",
    "canonical_json",
    "canonical_key",
    "coerce_number",
    "parse_json",
    "persistence_identity",
    "validate",
]
