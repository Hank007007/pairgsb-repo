"""Append-only audit trail for rotation rounds.

See ``docs/rotation.md`` section 7 for the fields and rollback contract.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime

from rotorch.backends.base import utcnow


@dataclass(frozen=True)
class AuditEntry:
    rotation_id: str
    step_id: str
    backend: str
    action: str
    at: datetime
    previous_version: int | None
    current_version: int | None
    detail: dict = field(default_factory=dict)

    def to_dict(self) -> dict:
        return {
            "rotation_id": self.rotation_id,
            "step_id": self.step_id,
            "backend": self.backend,
            "action": self.action,
            "at": self.at.isoformat(),
            "previous_version": self.previous_version,
            "current_version": self.current_version,
            "detail": dict(self.detail),
        }


class AuditLog:
    """In-memory append-only audit log."""

    def __init__(self, clock=utcnow) -> None:
        self._clock = clock
        self._entries: list[AuditEntry] = []

    def record(
        self,
        rotation_id: str,
        step_id: str,
        backend: str,
        action: str,
        *,
        result=None,
        detail: dict | None = None,
    ) -> AuditEntry:
        moment = self._clock()
        if result is not None:
            previous_version = result.current.version
            current_version = result.current.version
        else:
            previous_version = None
            current_version = None

        entry = AuditEntry(
            rotation_id=rotation_id,
            step_id=step_id,
            backend=backend,
            action=action,
            at=moment,
            previous_version=previous_version,
            current_version=current_version,
            detail=dict(detail or {}),
        )
        self._entries.append(entry)
        return entry

    def entries(
        self,
        rotation_id: str | None = None,
        backend: str | None = None,
        action: str | None = None,
    ) -> tuple[AuditEntry, ...]:
        selected = self._entries
        if rotation_id is not None:
            selected = [e for e in selected if e.rotation_id == rotation_id]
        if backend is not None:
            selected = [e for e in selected if e.backend == backend]
        if action is not None:
            selected = [e for e in selected if e.action == action]
        return tuple(selected)

    def last_applied(self, rotation_id: str, backend: str) -> AuditEntry | None:
        for entry in reversed(self._entries):
            if (
                entry.rotation_id == rotation_id
                and entry.backend == backend
                and entry.action == "apply"
            ):
                return entry
        return None

    def __len__(self) -> int:
        return len(self._entries)
