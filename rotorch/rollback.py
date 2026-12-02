"""Audit-driven rollback of a rotation round.

See ``docs/rotation.md`` section 7.2 and 7.3.
"""

from __future__ import annotations

from dataclasses import dataclass

from rotorch.audit import AuditLog
from rotorch.backends.base import Backend


@dataclass(frozen=True)
class RollbackRecord:
    step_id: str
    backend: str
    restored_version: int | None

    def to_dict(self) -> dict:
        return {
            "step_id": self.step_id,
            "backend": self.backend,
            "restored_version": self.restored_version,
        }


def rollback(
    audit: AuditLog,
    backends: dict[str, Backend],
    rotation_id: str,
) -> list[RollbackRecord]:
    """Restore every backend touched by ``rotation_id`` to its prior version.

    The audit is walked in reverse so dependents are undone before the steps
    they depend on.  Each backend is restored at most once, from the
    ``previous_version`` of its most recent successful apply.
    """
    seen: set[str] = set()
    restored: list[RollbackRecord] = []

    for entry in reversed(audit.entries(rotation_id=rotation_id, action="apply")):
        if entry.backend in seen:
            continue
        seen.add(entry.backend)

        backend = backends.get(entry.backend)
        if backend is None:
            raise KeyError(f"no backend registered for {entry.backend}")

        previous_version = entry.previous_version
        if previous_version is None:
            current = backend.current()
            if current is not None:
                backend.expire(current.version)
        else:
            backend.restore(previous_version)

        audit.record(
            rotation_id,
            entry.step_id,
            entry.backend,
            "rollback",
            detail={"restored_version": previous_version},
        )
        restored.append(
            RollbackRecord(
                step_id=entry.step_id,
                backend=entry.backend,
                restored_version=previous_version,
            )
        )

    return restored
