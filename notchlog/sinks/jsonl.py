"""Local JSONL audit sink.

Each event is written as a single JSON object followed by ``\\n``.
"""

from __future__ import annotations

import os
from collections.abc import Mapping
from pathlib import Path
from typing import Any

from .. import sanitize, schema

MAX_BYTES = 16384


def build_record(event: Mapping[str, Any]) -> dict[str, Any]:
    """Assemble the record that will be serialised for *event*."""
    record: dict[str, Any] = dict(schema.core_fields(event))
    record["event"] = schema.event_type(event)
    record["severity"] = schema.normalize_severity(event.get("severity"))
    record["extra"] = schema.extra_of(event)
    return record


def format_line(event: Mapping[str, Any], limit: int = MAX_BYTES) -> str:
    """Serialise *event* to one JSON line (without the trailing newline)."""
    record = build_record(event)
    return sanitize.truncate_json(record, limit)


def emit(event: Mapping[str, Any], target: Mapping[str, Any], limit: int = MAX_BYTES) -> None:
    """Append *event* to the audit file described by *target*."""
    path = Path(target["path"])
    path.parent.mkdir(parents=True, exist_ok=True)
    line = format_line(event, limit)
    with open(path, "a", encoding="utf-8", newline="\n") as handle:
        handle.write(line + "\n")
        handle.flush()
        os.fsync(handle.fileno())
