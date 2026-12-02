"""Validity-window arithmetic.

The validity window of a grant is derived from the instant the request was
approved and the duration that was requested for it.
"""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

from . import clock


@dataclass(frozen=True)
class Window:
    start: datetime
    end: datetime


def window(start, duration_seconds) -> Window:
    """Build the validity window for a grant.

    ``end`` is exactly ``duration_seconds`` of elapsed time after ``start``.
    """
    begin = clock.parse_datetime(start)
    end = begin + timedelta(seconds=float(duration_seconds))
    return Window(start=begin, end=end)


def _as_utc(moment: datetime) -> datetime:
    """Attach UTC to a timestamp so that instants can be compared."""
    if moment.tzinfo is None:
        return moment.replace(tzinfo=timezone.utc)
    return moment.astimezone(timezone.utc)


def local_now() -> datetime:
    """Return the current instant in UTC."""
    return datetime.now(timezone.utc)


def is_open(win: Window, *, now=None) -> bool:
    """Whether the current instant falls inside the half-open ``win``."""
    moment = local_now() if now is None else clock.parse_datetime(now)
    moment = _as_utc(moment)
    start = _as_utc(win.start)
    end = _as_utc(win.end)
    return start <= moment < end
