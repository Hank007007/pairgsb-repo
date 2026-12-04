"""Event field definitions and normalization helpers.

The public event shape is described in ``docs/log-fields.md``.  This module
knows the canonical core field names, the accepted severity labels and the
small amount of coercion that the rest of the package relies on.
"""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

CORE_FIELDS: tuple[str, ...] = (
    "ts",
    "host",
    "app",
    "severity",
    "event",
    "msg",
    "actor",
)

EXTRA_FIELD = "extra"

SEVERITY_LABELS: tuple[str, ...] = (
    "debug",
    "info",
    "warning",
    "error",
    "critical",
)

FACILITY = 13  # log audit

SEVERITY_CODES: dict[str, int] = {
    "debug": 7,
    "info": 6,
    "warning": 4,
    "error": 3,
    "critical": 2,
}

CEF_SEVERITY: dict[str, int] = {
    "debug": 1,
    "info": 3,
    "warning": 5,
    "error": 7,
    "critical": 9,
}

_SEVERITY_ALIASES = {
    "warn": "warning",
    "err": "error",
    "crit": "critical",
    "fatal": "critical",
    "notice": "info",
}

# Internal transport keys that must not appear in an emitted record.
DENYLIST: frozenset[str] = frozenset({"_trace_id", "_source"})


def is_core_field(key: str) -> bool:
    """Return whether *key* belongs to the core field set."""
    return key in CORE_FIELDS


def core_fields(event: Mapping[str, Any]) -> dict[str, Any]:
    """Return the part of *event* that is emitted as top-level fields."""
    return {key: event[key] for key in CORE_FIELDS if key in event}


def extra_of(event: Mapping[str, Any]) -> dict[str, Any]:
    """Return everything in *event* that is not a core field.

    The explicit ``extra`` mapping is merged with any unknown top-level
    keys.  Unknown keys therefore never become top-level fields of their
    own, and the explicit ``extra`` mapping wins when a key occurs in both
    places.
    """
    combined: dict[str, Any] = {}
    for key, value in event.items():
        if key in CORE_FIELDS or key == EXTRA_FIELD or key in DENYLIST:
            continue
        combined[key] = value

    value = event.get(EXTRA_FIELD)
    if isinstance(value, Mapping):
        for key, item in value.items():
            if key in DENYLIST:
                continue
            combined[key] = item
    return combined


def normalize_severity(value: Any) -> str:
    """Map a raw severity value to one of :data:`SEVERITY_LABELS`."""
    text = str(value if value is not None else "info").strip().lower()
    text = _SEVERITY_ALIASES.get(text, text)
    if text not in SEVERITY_LABELS:
        return "info"
    return text


def severity_code(value: Any) -> int:
    """RFC 5424 severity code for *value*."""
    return SEVERITY_CODES[normalize_severity(value)]


def cef_severity(value: Any) -> int:
    """CEF severity number for *value*."""
    return CEF_SEVERITY[normalize_severity(value)]


def event_type(event: Mapping[str, Any]) -> str:
    """The routing key of *event*."""
    return str(event.get("event") or "").strip().lower()


def as_text(value: Any, default: str = "") -> str:
    """Coerce *value* to text without imposing an escaping policy."""
    if value is None:
        return default
    if isinstance(value, str):
        return value
    return str(value)


def as_epoch(value: Any) -> float:
    """Best-effort conversion of a timestamp value to epoch seconds."""
    if isinstance(value, (int, float)):
        return float(value)
    text = str(value or "").strip()
    try:
        return float(text)
    except ValueError:
        return 0.0
