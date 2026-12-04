"""Event routing: pick a sink based on the event type."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from . import schema
from .sinks import cef, jsonl, syslog

ROUTES: dict[str, str] = {
    "auth": "syslog",
    "audit": "jsonl",
    "alert": "cef",
}


class Router:
    """Holds the configured targets and dispatches events to them."""

    def __init__(self, targets: Mapping[str, Any] | None = None) -> None:
        self.targets: dict[str, Any] = dict(targets or {})
        self._debug_path = self.targets.get("jsonl", {}).get("path")

    def route(self, event: dict[str, Any]) -> str:
        """Return the sink name that handles *event*."""
        kind = schema.event_type(event)
        if kind == "debug":
            return "debug"
        if kind not in ROUTES:
            raise ValueError(f"unknown event type: {kind!r}")
        return ROUTES[kind]

    def dispatch(self, event: dict[str, Any]) -> None:
        """Send *event* to its sink."""
        kind = self.route(event)

        if kind == "debug":
            self._write_debug(event)
            return

        if kind == "syslog":
            syslog.emit(event, self.targets["syslog"])
        elif kind == "jsonl":
            jsonl.emit(event, self.targets["jsonl"])
        elif kind == "cef":
            cef.emit(event, self.targets["cef"])
        else:  # pragma: no cover - guarded by route()
            raise ValueError(f"unknown sink: {kind!r}")

    def _write_debug(self, event: dict[str, Any]) -> None:
        path = self._debug_path or self.targets["jsonl"]["path"]
        target = dict(self.targets.get("jsonl", {}))
        target["path"] = path
        jsonl.emit(event, target)
