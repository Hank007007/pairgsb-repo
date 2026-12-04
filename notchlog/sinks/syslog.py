"""RFC 5424 syslog sink."""

from __future__ import annotations

import time
from collections.abc import Mapping
from typing import Any

from .. import sanitize, schema
from ..transport import send_line, send_to_collector

SD_ID = "notchlog@32473"
MAX_BYTES = 8192


def _parameter_pairs(event: Mapping[str, Any]) -> list[tuple[str, str]]:
    """Structured-data parameters for *event*."""
    pairs: list[tuple[str, str]] = []
    actor = schema.as_text(event.get("actor"))
    if actor:
        pairs.append(("actor", actor))
    for key, value in schema.extra_of(event).items():
        pairs.append((schema.as_text(key), schema.as_text(value)))
    return pairs


def format_structured_data(pairs: list[tuple[str, str]]) -> str:
    """Render structured data for the given parameter pairs."""
    body = " ".join(
        f'{sanitize.normalize_sd_name(key)}="{sanitize.escape_syslog_sd_value(value)}"'
        for key, value in pairs
    )
    return f"[{SD_ID} {body}]" if body else f"[{SD_ID}]"


def _inside_sd_value(text: str) -> bool:
    """Return whether *text* ends inside a structured-data quoted value."""
    in_value = False
    escaped = False
    for char in text:
        if escaped:
            escaped = False
        elif char == "\\":
            escaped = True
        elif char == '"':
            in_value = not in_value
    return in_value


def _truncation_suffix(
    data: bytes,
    sd_start: int,
    sd_end: int,
    limit: int,
    marker_bytes: int,
) -> bytes:
    """Preserve the structured-data closers when the cut lands inside it."""
    suffix = b""
    for _ in range(4):
        budget = limit - marker_bytes - len(suffix)
        if budget < sd_start or budget >= sd_end:
            return b""
        sd_prefix = data[sd_start:budget].decode("utf-8", errors="ignore")
        wanted = b'"]' if _inside_sd_value(sd_prefix) else b"]"
        if wanted == suffix:
            return suffix
        suffix = wanted
    return suffix


def format_line(event: Mapping[str, Any], limit: int = MAX_BYTES) -> str:
    """Render a complete RFC 5424 line for *event*."""
    pri = schema.FACILITY * 8 + schema.severity_code(event.get("severity"))
    ts = time.strftime("%Y-%m-%dT%H:%M:%S.000Z", time.gmtime(schema.as_epoch(event.get("ts"))))
    host = sanitize.strip_control(schema.as_text(event.get("host"), "-")) or "-"
    app = sanitize.strip_control(schema.as_text(event.get("app"), "-")) or "-"
    msg = sanitize.escape_controls(schema.as_text(event.get("msg")))
    sd = format_structured_data(_parameter_pairs(event))

    header_prefix = f"<{pri}>1 {ts} {host} {app} - - "
    line = f"{header_prefix}{sd} {msg}"
    data = line.encode("utf-8")
    if len(data) <= limit:
        return line

    sd_start = len(header_prefix.encode("utf-8"))
    sd_end = sd_start + len(sd.encode("utf-8"))
    marker_bytes = len(sanitize.TRUNCATION_MARKER.encode("utf-8"))
    suffix = _truncation_suffix(data, sd_start, sd_end, limit, marker_bytes)
    return sanitize.truncate_bytes(data, limit, suffix=suffix)


def emit(event: Mapping[str, Any], target: Mapping[str, Any], limit: int = MAX_BYTES) -> None:
    """Write *event* to a syslog collector described by *target*."""
    line = format_line(event, limit)
    payload = line.encode("utf-8") + b"\n"
    collector = target.get("collector")
    if collector is not None:
        send_to_collector(collector, payload)
        return
    send_line(str(target["host"]), int(target["port"]), payload)
