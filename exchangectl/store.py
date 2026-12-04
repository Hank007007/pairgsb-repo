"""Bookkeeping for consumed request identifiers and token lifetimes."""

from __future__ import annotations

import threading
import time


class ReplayStore:
    """Tracks ``jti`` values that have already been used.

    Entries are dropped once the token they belong to has expired.
    """

    def __init__(self, clock=time.time) -> None:
        self._clock = clock
        self._entries: dict[str, int] = {}
        self._lock = threading.Lock()

    def seen(self, jti: str, expires_at: int) -> bool:
        """Return ``True`` when ``jti`` was already recorded, else record it."""
        now = int(self._clock())
        self._purge(now)
        if jti in self._entries:
            return True
        self._entries[jti] = int(expires_at)
        return False

    def _purge(self, now: int) -> None:
        with self._lock:
            expired = [key for key, exp in self._entries.items() if exp <= now]
            for key in expired:
                del self._entries[key]

    def __len__(self) -> int:
        return len(self._entries)


_default_store: ReplayStore | None = None
_default_lock = threading.Lock()


def default_store() -> ReplayStore:
    """Return the process-wide replay store."""
    global _default_store
    with _default_lock:
        if _default_store is None:
            _default_store = ReplayStore()
        return _default_store


def reset_default_store() -> None:
    """Discard the process-wide replay store."""
    global _default_store
    with _default_lock:
        _default_store = None
