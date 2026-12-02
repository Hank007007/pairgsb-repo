"""Step execution for a rotation round.

The executor walks the plan in the order it is given, drives each backend
through the generate / apply / finish flow, and writes an audit entry for every
observable action.  See ``docs/rotation.md`` sections 4, 6 and 7.
"""

from __future__ import annotations

import secrets
from dataclasses import dataclass, field

from rotorch.audit import AuditLog
from rotorch.backends.base import (
    Backend,
    BackendError,
    ConflictError,
    TransientError,
    utcnow,
)
from rotorch.planner import Step
from rotorch.rollback import RollbackRecord, rollback


class StepFailed(Exception):
    """A step could not be completed."""

    def __init__(self, step: Step, message: str) -> None:
        super().__init__(f"{step.step_id}: {message}")
        self.step = step
        self.message = message


class RotationFailed(Exception):
    """A rotation round stopped at ``failed_step``."""

    def __init__(
        self,
        rotation_id: str,
        failed_step: Step,
        completed: list[str],
        rollback_records: list[RollbackRecord] | None = None,
    ) -> None:
        super().__init__(f"rotation {rotation_id} failed at {failed_step.step_id}")
        self.rotation_id = rotation_id
        self.failed_step = failed_step
        self.completed = completed
        self.rollback_records = rollback_records or []


@dataclass
class RotationResult:
    rotation_id: str
    order: list[str] = field(default_factory=list)

    def to_dict(self) -> dict:
        return {"rotation_id": self.rotation_id, "order": list(self.order)}


class Executor:
    """Runs rotation steps against registered backends."""

    def __init__(
        self,
        backends,
        audit: AuditLog | None = None,
        *,
        max_attempts: int = 3,
        clock=utcnow,
    ) -> None:
        self._backends: dict[str, Backend] = {backend.name: backend for backend in backends}
        self.audit = audit if audit is not None else AuditLog(clock=clock)
        self.max_attempts = max_attempts
        self._clock = clock

    # -- public API -----------------------------------------------------

    def run(self, steps, rotation_id: str) -> RotationResult:
        """Execute ``steps`` in the given order."""
        result = RotationResult(rotation_id=rotation_id)
        completed: list[str] = []
        for step in steps:
            try:
                self.run_step(step, rotation_id)
            except StepFailed as exc:
                records = rollback(self.audit, self._backends, rotation_id)
                raise RotationFailed(
                    rotation_id,
                    failed_step=step,
                    completed=completed,
                    rollback_records=records,
                ) from exc
            completed.append(step.step_id)
            result.order.append(step.step_id)
        return result

    def run_step(
        self,
        step: Step,
        rotation_id: str,
        attempt: int = 0,
    ) -> "object":
        backend = self._backend_for(step)
        idempotency_key = (
            f"{rotation_id}:{step.step_id}:{secrets.token_hex(8)}"
        )
        value = backend.generate_value(step.step_id)

        try:
            applied = backend.apply(step, idempotency_key, value)
        except ConflictError as exc:
            raise StepFailed(
                step, f"backend reported a conflict: {exc}"
            ) from exc
        except TransientError as exc:
            self.audit.record(
                rotation_id,
                step.step_id,
                step.backend,
                "retry",
                detail={"attempt": attempt + 1, "reason": str(exc)},
            )
            if attempt + 1 < self.max_attempts:
                return self.run_step(step, rotation_id, attempt + 1)
            raise StepFailed(step, f"exhausted retries: {exc}") from exc
        except BackendError as exc:
            raise StepFailed(step, str(exc)) from exc

        self.audit.record(
            rotation_id,
            step.step_id,
            step.backend,
            "apply",
            result=applied,
        )
        self.finish_step(step, rotation_id, backend, applied)
        return applied

    def finish_step(self, step: Step, rotation_id: str, backend: Backend, applied) -> None:
        """Close the dual-write window for the version this step replaced."""
        previous_version = applied.previous_version
        if previous_version is None:
            return

        previous = backend.get_version(previous_version)
        expires_at = previous.expires_at
        if expires_at is None:
            return

        moment = backend.now()
        if moment >= expires_at:
            backend.expire(previous_version)
            self.audit.record(
                rotation_id,
                step.step_id,
                step.backend,
                "expire",
                detail={"version": previous_version},
            )
            backend.drop_history(applied.current.version)
            self.audit.record(
                rotation_id,
                step.step_id,
                step.backend,
                "cleanup",
                detail={"kept_version": applied.current.version},
            )

    # -- internals ------------------------------------------------------

    def _backend_for(self, step: Step) -> Backend:
        backend = self._backends.get(step.backend)
        if backend is None:
            raise StepFailed(step, f"no backend registered for {step.backend!r}")
        return backend
