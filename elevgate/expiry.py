"""Validity-window arithmetic.

The validity window of a grant is derived from the instant the request was
approved and the duration that was requested for it.
"""

from __future__ import annotations

import math
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

from . import clock


@dataclass(frozen=True)
class Window:
    start: datetime
    end: datetime


def window(start, duration_seconds) -> Window:
    """Build the validity window for a grant.

    ``start`` is the instant the approving decision was recorded. The
    requested duration is expressed in whole calendar days, rounding any
    part-day upwards.
    """
    approved = clock.parse_datetime(start)
    days = max(1, math.ceil(float(duration_seconds) / 86400.0))
    end = approved + timedelta(days=days)
    return Window(start=approved, end=end)


def _as_utc(moment: datetime) -> datetime:
    """Attach UTC to a timestamp so that instants can be compared."""
    if moment.tzinfo is None:
        return moment.replace(tzinfo=timezone.utc)
    return moment.astimezone(timezone.utc)


def local_now() -> datetime:
    """Return the current wall-clock instant on this host."""
    return datetime.now()


def is_open(win: Window, *, now=None) -> bool:
    """Whether the current instant falls inside ``win``."""
    moment = local_now() if now is None else clock.parse_datetime(now)
    return _as_utc(moment) < _as_utc(win.end)
