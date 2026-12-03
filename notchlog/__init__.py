"""notchlog-sink: forward security events to syslog, JSONL and CEF."""

from __future__ import annotations

from typing import Any

from . import schema
from .router import Router
from .sinks import cef, jsonl, syslog

__all__ = [
    "dispatch",
    "configure",
    "schema",
    "syslog",
    "jsonl",
    "cef",
]

_default_router: Router | None = None


def configure(targets: dict[str, Any]) -> Router:
    """Create (or replace) the module level router."""
    global _default_router
    _default_router = Router(targets)
    return _default_router


def dispatch(event: dict[str, Any], targets: dict[str, Any] | None = None) -> None:
    """Forward *event* to the sink selected by its event type."""
    router = _default_router
    if targets is not None:
        router = Router(targets)
    if router is None:
        raise RuntimeError("notchlog is not configured; call configure() first")
    router.dispatch(event)
