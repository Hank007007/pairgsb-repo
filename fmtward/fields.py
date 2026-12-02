"""Field path policy for notification templates."""

from __future__ import annotations

import re
from collections.abc import Mapping
from typing import Any

from .errors import InvalidFieldError

FIELD_WHITELIST: frozenset[str] = frozenset(
    {
        "user.name",
        "user.email",
        "user.first_name",
        "user.locale",
        "order.id",
        "order.number",
        "order.total",
        "order.currency",
        "tenant.name",
        "tenant.support_email",
        "branding.signature",
        "links.verify_url",
        "links.unsubscribe_url",
    }
)

ROOTS: frozenset[str] = frozenset(path.split(".", 1)[0] for path in FIELD_WHITELIST)

SEGMENT_RE = re.compile(r"^[A-Za-z][A-Za-z0-9_]*$")
MAX_PATH_SEGMENTS = 3
MAX_PATH_LENGTH = 64


def is_well_formed(path: str) -> bool:
    """Return whether *path* follows the field path grammar."""

    if not isinstance(path, str) or not path or len(path) > MAX_PATH_LENGTH:
        return False
    parts = path.split(".")
    if not 1 <= len(parts) <= MAX_PATH_SEGMENTS:
        return False
    return all(SEGMENT_RE.match(part) is not None for part in parts)


def validate_path(path: str) -> None:
    """Raise :class:`InvalidFieldError` unless *path* may be used."""

    if not isinstance(path, str):
        raise InvalidFieldError(f"field path must be a string: {path!r}")
    if not is_well_formed(path) or path not in FIELD_WHITELIST:
        raise InvalidFieldError(
            f"field path is not available in templates: {path!r}"
        )


def lookup(context: Mapping[str, Any], path: str) -> Any:
    """Read *path* from *context* using mapping access only.

    Resolution never falls back to Python attribute access: object
    attributes, methods and class metadata are not template data. A missing
    segment or a non-mapping intermediate value raises
    :class:`InvalidFieldError`.
    """

    value: Any = context
    for part in path.split("."):
        if isinstance(value, Mapping):
            try:
                value = value[part]
                continue
            except KeyError:
                pass
        raise InvalidFieldError(
            f"field path {path!r} cannot be resolved at segment {part!r}"
        )
    return value


def _lookup(context: Mapping[str, Any], path: str) -> Any:
    """Backwards-compatible alias for :func:`lookup`."""

    return lookup(context, path)
