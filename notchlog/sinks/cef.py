"""CEF sink for the SIEM collector."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from .. import sanitize, schema
from ..transport import send_line, send_to_collector

VENDOR = "Notch"
PRODUCT = "notchlog"
DEVICE_VERSION = "1.0"
MAX_BYTES = 4096


def _extension_pairs(event: Mapping[str, Any]) -> list[tuple[str, str]]:
    pairs: list[tuple[str, str]] = [
        ("suser", schema.as_text(event.get("actor"))),
        ("msg", schema.as_text(event.get("msg"))),
        ("app", schema.as_text(event.get("app"))),
        ("rt", str(int(schema.as_epoch(event.get("ts")) * 1000))),
    ]
    for key, value in schema.extra_of(event).items():
        pairs.append((schema.as_text(key), schema.as_text(value)))
    return pairs


def format_header(event: Mapping[str, Any]) -> str:
    """CEF header: ``CEF:0|vendor|product|version|event|msg|severity|``."""
    event_id = sanitize.escape_cef_header(schema.event_type(event))
    name = sanitize.escape_cef_header(schema.as_text(event.get("msg")))
    severity = schema.cef_severity(event.get("severity"))
    return f"CEF:0|{VENDOR}|{PRODUCT}|{DEVICE_VERSION}|{event_id}|{name}|{severity}|"


def format_extension(event: Mapping[str, Any]) -> str:
    """CEF extension: ``key=value`` pairs separated by spaces."""
    parts = [
        f"{sanitize.escape_cef_name(key)}={sanitize.escape_cef(value)}"
        for key, value in _extension_pairs(event)
    ]
    return " ".join(parts)


def format_line(event: Mapping[str, Any], limit: int = MAX_BYTES) -> str:
    """Render a complete CEF line."""
    line = format_header(event) + format_extension(event)
    data = line.encode("utf-8")
    if len(data) <= limit:
        return line
    return sanitize.truncate_bytes(data, limit)


def emit(event: Mapping[str, Any], target: Mapping[str, Any], limit: int = MAX_BYTES) -> None:
    """Send *event* to the CEF collector described by *target*."""
    line = format_line(event, limit)
    payload = line.encode("utf-8") + b"\n"
    collector = target.get("collector")
    if collector is not None:
        send_to_collector(collector, payload)
        return
    send_line(str(target["host"]), int(target["port"]), payload)
