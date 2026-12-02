"""Append-only audit log."""

from __future__ import annotations

from dataclasses import dataclass, field

from . import clock


@dataclass
class Event:
    seq: int
    at: str
    type: str
    actor: str
    grant_id: str | None = None
    request_id: str | None = None
    detail: dict = field(default_factory=dict)


class AuditLog:
    """Records lifecycle events for later review.

    Events concerning a grant are indexed by ``(grant_id, event_type)`` so the
    log can answer per-grant questions quickly.
    """

    def __init__(self) -> None:
        self._events: list[Event] = []
        self._grant_index: dict[tuple[str, str], Event] = {}
        self._next_seq = 1

    def record(self, event_type, *, actor="system", grant_id=None,
               request_id=None, detail=None) -> Event:
        """Append one event and return it."""
        if grant_id is not None:
            key = (grant_id, event_type)
            existing = self._grant_index.get(key)
            if existing is not None:
                return existing
        event = Event(
            seq=self._next_seq,
            at=clock.utc_iso(),
            type=event_type,
            actor=actor,
            grant_id=grant_id,
            request_id=request_id,
            detail=dict(detail or {}),
        )
        self._next_seq += 1
        self._events.append(event)
        if grant_id is not None:
            self._grant_index[(grant_id, event_type)] = event
        return event

    def events(self) -> list[Event]:
        return list(self._events)

    def by_grant(self, grant_id: str) -> list[Event]:
        return [e for e in self._events if e.grant_id == grant_id]

    def by_type(self, event_type: str) -> list[Event]:
        return [e for e in self._events if e.type == event_type]

    def use_count(self, grant_id: str) -> int:
        return len(
            [e for e in self.by_grant(grant_id) if e.type == "grant.used"]
        )
