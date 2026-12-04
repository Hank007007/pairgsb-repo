"""Shared cleaning and truncation helpers for every sink.

All three sinks call into this module so that byte limits and control
character handling are applied consistently.  See ``docs/log-fields.md``
§5 for the rules implemented here.
"""

from __future__ import annotations

import json
import re
import unicodedata
from collections.abc import Mapping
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
    "|": "\\|",
    "\n": "\\n",
    "\r": "\\r",
    "\t": "\\t",
}

_CEF_HEADER_ESCAPE = {
    "\\": "\\\\",
    "|": "\\|",
}

_SD_NAME_FORBIDDEN = frozenset(' =]"')


def strip_control(text: str) -> str:
    """Remove control characters that have no textual representation."""
    return "".join(char for char in text if unicodedata.category(char) != "Cc")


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
        elif unicodedata.category(char) == "Cc":
            out.append("\\u%04x" % ord(char))
        else:
            out.append(char)
    return "".join(out)


def escape_cef_header(text: str) -> str:
    """Escape a CEF header field and remove line separators."""
    text = escape_controls(text)
    out: list[str] = []
    for char in text:
        out.append(_CEF_HEADER_ESCAPE.get(char, char))
    return "".join(out)


def escape_cef_name(text: Any) -> str:
    """Return a single safe CEF extension key."""
    text = schema.as_text(text)
    out: list[str] = []
    for char in text:
        if char == " ":
            out.append("_")
        elif char in _CEF_ESCAPE:
            out.append(_CEF_ESCAPE[char])
        elif unicodedata.category(char) == "Cc":
            out.append("_")
        else:
            out.append(char)
    return "".join(out) or "_"


def escape_syslog_sd_value(text: str) -> str:
    """Escape a syslog structured-data PARAM-VALUE."""
    text = escape_controls(text)
    out: list[str] = []
    for char in text:
        if char == "\\":
            out.append("\\\\")
        elif char == '"':
            out.append('\\"')
        elif char == "]":
            out.append("\\]")
        else:
            out.append(char)
    return "".join(out)


def normalize_sd_name(name: Any) -> str:
    """Return a valid syslog structured-data PARAM-NAME."""
    text = schema.as_text(name)
    out: list[str] = []
    for char in text:
        if char in _SD_NAME_FORBIDDEN or unicodedata.category(char) == "Cc":
            out.append("_")
        else:
            out.append(char)
    return "".join(out) or "_"


def clip_text(text: str, limit: int, marker: str = TRUNCATION_MARKER) -> str:
    """Clip *text* to *limit* bytes, marking the cut."""
    if limit <= 0:
        return ""
    data = text.encode("utf-8")
    if len(data) <= limit:
        return text
    return truncate_bytes(data, limit, marker)


def _trim_partial_escape(text: str) -> str:
    """Remove an incomplete trailing escape sequence from *text*."""
    match = re.search(r"\\u[0-9A-Fa-f]{0,3}$", text)
    if match is not None:
        before = text[: match.start()]
        run = len(before) - len(before.rstrip("\\"))
        if run % 2 == 0:
            text = before

    run = len(text) - len(text.rstrip("\\"))
    if run % 2 == 1:
        text = text[:-1]
    return text


def truncate_bytes(
    data: bytes,
    limit: int,
    marker: str = TRUNCATION_MARKER,
    suffix: bytes | str = b"",
) -> str:
    """Cut a byte string to *limit* bytes.

    The function is used by the sinks after the wire encoding has been
    assembled.  The result is decoded as UTF-8, the cut falls on a code
    point boundary, and *marker* is appended after the cut.  A *suffix*
    keeps structural closing delimiters that must survive the cut.
    """
    if limit <= 0:
        return ""
    if len(data) <= limit:
        return data.decode("utf-8", errors="strict")

    if isinstance(suffix, str):
        suffix = suffix.encode("utf-8")

    marker_bytes = marker.encode("utf-8")
    if len(marker_bytes) + len(suffix) > limit:
        room = max(limit - len(suffix), 0)
        marker_bytes = marker_bytes[:room]

    budget = max(limit - len(marker_bytes) - len(suffix), 0)
    prefix = data[:budget].decode("utf-8", errors="ignore")
    prefix = _trim_partial_escape(prefix)

    return prefix + marker_bytes.decode("utf-8") + suffix.decode("utf-8")


def _max_json_string_length(value: Any) -> int:
    if isinstance(value, str):
        return len(value)
    if isinstance(value, Mapping):
        return max((_max_json_string_length(item) for item in value.values()), default=0)
    if isinstance(value, (list, tuple)):
        return max((_max_json_string_length(item) for item in value), default=0)
    return 0


def _clip_json_strings(
    value: Any,
    max_chars: int,
    marker: str,
    protect: int = 0,
) -> Any:
    if isinstance(value, str):
        if len(value) <= max_chars or len(value) <= protect:
            return value
        if max_chars <= 0:
            return ""
        if max_chars < len(marker):
            return value[:max_chars]
        return value[: max_chars - len(marker)] + marker
    if isinstance(value, Mapping):
        return {
            key: _clip_json_strings(item, max_chars, marker, protect)
            for key, item in value.items()
        }
    if isinstance(value, (list, tuple)):
        return [
            _clip_json_strings(item, max_chars, marker, protect)
            for item in value
        ]
    return value


def _serialize_json(value: Any, compact: bool) -> str:
    separators = (",", ":") if compact else None
    return json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=separators,
    )


def truncate_json(record: Any, limit: int, marker: str = TRUNCATION_MARKER) -> str:
    """Return a valid JSON document that fits within *limit* bytes."""
    full = _serialize_json(record, compact=False)
    if len(full.encode("utf-8")) <= limit:
        return full

    protect = 8

    def fit(value: Any) -> str | None:
        max_length = _max_json_string_length(value)
        if max_length < len(marker):
            return None
        for compact in (False, True):
            best: str | None = None
            low, high = len(marker), max_length
            while low <= high:
                mid = (low + high) // 2
                candidate = _serialize_json(
                    _clip_json_strings(value, mid, marker, protect),
                    compact,
                )
                if len(candidate.encode("utf-8")) <= limit:
                    best = candidate
                    low = mid + 1
                else:
                    high = mid - 1
            if best is not None and marker in best:
                return best
        return None

    candidates: list[Any] = [record]
    core = dict(record)
    core.pop("extra", None)
    candidates.append(core)

    current = dict(core)
    for key in ("ts", "actor", "app", "host"):
        current.pop(key, None)
        candidates.append(dict(current))

    for keep in (("event", "msg"), ("severity", "msg"), ("msg",)):
        candidates.append({key: core[key] for key in keep if key in core})

    for candidate in candidates:
        fitted = fit(candidate)
        if fitted is not None:
            return fitted

    minimal = _serialize_json({"msg": marker}, compact=True)
    if len(minimal.encode("utf-8")) <= limit:
        return minimal
    empty = "{}"
    return empty if len(empty.encode("utf-8")) <= limit else ""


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
