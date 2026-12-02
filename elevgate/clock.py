"""Clock helpers.

The service contract uses UTC. Timestamps written to requests, approvals, and
grants are naive ISO-8601 strings representing UTC instants so they round-trip
through JSON without carrying a machine-local offset.
"""

from __future__ import annotations

from datetime import datetime, timezone


def utc_now() -> datetime:
    """Return the current instant as a naive UTC datetime."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


def utc_iso() -> str:
    """Return the current instant as a naive ISO-8601 UTC string."""
    return utc_now().isoformat()


def parse_datetime(value) -> datetime:
    """Coerce a datetime or ISO-8601 string to a naive datetime.

    Aware inputs are converted to UTC first. Naive inputs are taken as already
    being in the service's UTC representation.
    """
    if isinstance(value, datetime):
        moment = value
    else:
        moment = datetime.fromisoformat(str(value))
    if moment.tzinfo is not None:
        moment = moment.astimezone(timezone.utc).replace(tzinfo=None)
    return moment
