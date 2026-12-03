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
    extra = event.get("extra")
    if isinstance(extra, Mapping):
        for key, value in extra.items():
            pairs.append((schema.as_text(key), schema.as_text(value)))
    return pairs


def format_structured_data(pairs: list[tuple[str, str]]) -> str:
    """Render structured data for the given parameter pairs."""
    body = " ".join(f"{key} {value}" for key, value in pairs)
    return f"[{SD_ID} {body}]" if body else f"[{SD_ID}]"


def format_line(event: Mapping[str, Any], limit: int = MAX_BYTES) -> str:
    """Render a complete RFC 5424 line for *event*."""
    pri = schema.FACILITY * 8 + schema.severity_code(event.get("severity"))
    ts = time.strftime("%Y-%m-%dT%H:%M:%S.000Z", time.gmtime(schema.as_epoch(event.get("ts"))))
    host = sanitize.strip_control(schema.as_text(event.get("host"), "-")) or "-"
    app = sanitize.strip_control(schema.as_text(event.get("app"), "-")) or "-"
    msg = schema.as_text(event.get("msg"))
    sd = format_structured_data(_parameter_pairs(event))

    header = f"<{pri}>1 {ts} {host} {app} - - {sd} "
    data = (header + msg).encode("utf-8")
    return sanitize.truncate_bytes(data, limit)


def emit(event: Mapping[str, Any], target: Mapping[str, Any], limit: int = MAX_BYTES) -> None:
    """Write *event* to a syslog collector described by *target*."""
    line = format_line(event, limit)
    payload = line.encode("utf-8") + b"\n"
    collector = target.get("collector")
    if collector is not None:
        send_to_collector(collector, payload)
        return
    send_line(str(target["host"]), int(target["port"]), payload)
