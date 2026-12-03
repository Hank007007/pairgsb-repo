"""Local JSONL audit sink.

Each event is written as a single JSON object followed by ``\\n``.
"""

from __future__ import annotations

import json
import os
from collections.abc import Mapping
from pathlib import Path
from typing import Any

from .. import schema

MAX_BYTES = 16384


def build_record(event: Mapping[str, Any]) -> dict[str, Any]:
    """Assemble the record that will be serialised for *event*."""
    record: dict[str, Any] = dict(schema.core_fields(event))
    record["event"] = schema.event_type(event)
    record["severity"] = schema.normalize_severity(event.get("severity"))
    record.update(event.get("extra") or {})
    return record


def format_line(event: Mapping[str, Any], limit: int = MAX_BYTES) -> str:
    """Serialise *event* to one JSON line (without the trailing newline)."""
    line = json.dumps(build_record(event), ensure_ascii=False, sort_keys=True)
    if len(line.encode("utf-8")) > limit:
        line = line.encode("utf-8")[:limit].decode("utf-8", errors="ignore")
    return line


def emit(event: Mapping[str, Any], target: Mapping[str, Any], limit: int = MAX_BYTES) -> None:
    """Append *event* to the audit file described by *target*."""
    path = Path(target["path"])
    path.parent.mkdir(parents=True, exist_ok=True)
    line = format_line(event, limit)
    with open(path, "a", encoding="utf-8", newline="\n") as handle:
        handle.write(line + "\n")
        handle.flush()
        os.fsync(handle.fileno())
