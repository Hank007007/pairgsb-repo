"""Shared cleaning and truncation helpers for every sink.

All three sinks call into this module so that byte limits and control
character handling are applied consistently.  See ``docs/log-fields.md``
§5 for the rules implemented here.
"""

from __future__ import annotations

import unicodedata
from typing import Any

from . import schema

TRUNCATION_MARKER = "..."

_CONTROL_MAP = {
    "\n": "\\n",
    "\r": "\\r",
    "\t": "\\t",
    "\x00": "\\0",
}

_CEF_ESCAPE = {
    "\\": "\\\\",
    "=": "\\=",
    "\n": "\\n",
    "\r": "\\r",
}


def strip_control(text: str) -> str:
    """Remove control characters that have no textual representation."""
    out: list[str] = []
    for char in text:
        if char in ("\n", "\r", "\t"):
            out.append(char)
        elif unicodedata.category(char) == "Cc":
            continue
        else:
            out.append(char)
    return "".join(out)


def escape_controls(text: str) -> str:
    """Replace newlines and other controls with visible escapes."""
    out: list[str] = []
    for char in text:
        if char in _CONTROL_MAP:
            out.append(_CONTROL_MAP[char])
        elif unicodedata.category(char) == "Cc":
            out.append("\\u%04x" % ord(char))
        else:
            out.append(char)
    return "".join(out)


def escape_cef(text: str) -> str:
    """Escape a CEF extension value."""
    out: list[str] = []
    for char in text:
        if char in _CEF_ESCAPE:
            out.append(_CEF_ESCAPE[char])
        else:
            out.append(char)
    return "".join(out)


def clip_text(text: str, limit: int, marker: str = TRUNCATION_MARKER) -> str:
    """Clip *text* to *limit* characters, marking the cut."""
    if limit <= 0:
        return ""
    if len(text) <= limit:
        return text
    if len(marker) >= limit:
        return text[:limit]
    return text[: limit - len(marker)] + marker


def truncate_bytes(data: bytes, limit: int, marker: str = TRUNCATION_MARKER) -> str:
    """Cut a byte string to *limit* bytes.

    The function is used by the sinks after the wire encoding has been
    assembled.  The result is decoded as UTF-8.
    """
    if limit <= 0:
        return ""
    if len(data) <= limit:
        return data.decode("utf-8", errors="strict")
    return data[:limit].decode("utf-8", errors="ignore")


def clean_value(value: Any) -> str:
    """Normalise an arbitrary field value for textual output."""
    return escape_controls(schema.as_text(value))


def prepare(event: dict[str, Any]) -> tuple[dict[str, Any], dict[str, Any]]:
    """Split *event* into its top-level record and its ``extra`` mapping."""
    if not isinstance(event, dict):
        raise TypeError("event must be a dict")

    core = schema.core_fields(event)
    core["ts"] = schema.as_epoch(event.get("ts"))
    for key in ("host", "app", "msg", "actor"):
        if key in core:
            core[key] = schema.as_text(core[key])
    core["event"] = schema.event_type(event)
    core["severity"] = schema.normalize_severity(event.get("severity"))

    return core, schema.extra_of(event)
