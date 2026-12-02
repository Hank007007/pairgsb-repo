"""Exception hierarchy shared by the intake pipeline.

Every exception carries a stable ``code`` so callers can map failures onto
their own transport-level error envelopes without matching on message text.
"""

from __future__ import annotations


class JsonSieveError(Exception):
    """Base class for all intake failures."""

    code = "jsonsieve_error"

    def __init__(self, message: str, *, path: str | None = None) -> None:
        super().__init__(message)
        self.message = message
        self.path = path

    def __str__(self) -> str:  # pragma: no cover - trivial
        if self.path is None:
            return self.message
        return f"{self.path}: {self.message}"


class ParseError(JsonSieveError):
    """The payload is not a well-formed JSON document."""

    code = "parse_error"


class LimitExceeded(ParseError):
    """A structural limit from docs/normalize.md section 6.3 was exceeded."""

    code = "limit_exceeded"


class NumberOutOfRange(JsonSieveError):
    """A number literal cannot be represented under the intake rules."""

    code = "number_out_of_range"


class DuplicateKeyError(JsonSieveError):
    """The same canonical key occurs more than once in one object."""

    code = "duplicate_key"


class PrototypeKeyError(JsonSieveError):
    """A key reserved by docs/normalize.md section 9.2 was seen."""

    code = "prototype_key"


class SchemaError(JsonSieveError):
    """The document does not satisfy the tenant schema."""

    code = "schema_error"
