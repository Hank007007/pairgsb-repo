"""Audit trail for authorization decisions.

Every decision made by ``/authorize`` produces one JSON line.  A line
carries the request id, the ``client_id``, the decision and the grant
outcome, the user (when known) and the timestamp.  The record must remain
useful for forensics without itself becoming a place where live secrets
are copied.
"""

from __future__ import annotations

import json
import sys
import threading
import uuid
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, TextIO

__all__ = ["AuditLog", "audit"]

_TRACE_KEY = "trace_id"


class AuditLog:
    """Append-only audit sink, one JSON object per line."""

    def __init__(self, stream: TextIO | None = None, path: str | Path | None = None) -> None:
        self._lock = threading.Lock()
        self._stream = stream
        if stream is None and path is not None:
            self._stream = open(path, "a", encoding="utf-8")
        if self._stream is None:
            self._stream = sys.stdout

    def write(self, **fields: Any) -> dict[str, Any]:
        record = dict(fields)
        record.setdefault(_TRACE_KEY, uuid.uuid4().hex)
        record.setdefault("ts", datetime.now(timezone.utc).isoformat())
        line = json.dumps(record, ensure_ascii=False, sort_keys=True)
        with self._lock:
            self._stream.write(line + "\n")
            self._stream.flush()
        return record


#: Process-wide audit sink.  Applications may replace it at startup.
audit: AuditLog = AuditLog()
