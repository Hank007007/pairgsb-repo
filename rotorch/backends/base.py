"""Shared contract implemented by every backend adapter.

A backend owns a versioned credential history.  Writing a credential creates a
new version and leaves the previous one in place for the duration of the
dual-write window (see ``docs/rotation.md`` section 5).
"""

from __future__ import annotations

import secrets
from dataclasses import dataclass, replace
from datetime import datetime, timedelta, timezone
from typing import Callable

Clock = Callable[[], datetime]


def utcnow() -> datetime:
    """Default wall clock used by backends."""
    return datetime.now(timezone.utc)


class BackendError(Exception):
    """Base class for backend failures."""


class TransientError(BackendError):
    """A retryable failure, e.g. a timeout or a dropped connection."""


class ConflictError(BackendError):
    """The idempotency key has already been applied by this backend.

    Carries the result of the original write so callers can continue as if the
    request had just succeeded.
    """

    def __init__(self, message: str, result: "ApplyResult | None" = None) -> None:
        super().__init__(message)
        self.result = result


class NotFoundError(BackendError):
    """The requested credential version does not exist."""


@dataclass(frozen=True)
class CredentialVersion:
    """One immutable entry in a backend's credential history."""

    version: int
    value: str
    created_at: datetime
    expires_at: datetime | None = None
    revoked: bool = False

    def to_dict(self) -> dict:
        return {
            "version": self.version,
            "value": self.value,
            "created_at": self.created_at.isoformat(),
            "expires_at": None if self.expires_at is None else self.expires_at.isoformat(),
            "revoked": self.revoked,
        }


@dataclass(frozen=True)
class ApplyResult:
    """Outcome of a successful (or previously applied) write."""

    current: CredentialVersion
    previous_version: int | None

    def to_dict(self) -> dict:
        return {
            "current": self.current.to_dict(),
            "previous_version": self.previous_version,
        }


def grace_ok(
    created_at: datetime,
    expires_at: datetime | None,
    at: datetime,
) -> bool:
    """Return whether a credential is still usable at ``at``.

    The grace window is closed: a credential created at ``created_at`` with an
    ``expires_at`` is usable for every ``at`` in ``[created_at, expires_at]``.
    """
    if expires_at is None:
        return at >= created_at
    return created_at <= at <= expires_at


class Backend:
    """Versioned credential store shared by all adapters."""

    name = "base"
    value_prefix = "cred"
    window = timedelta(minutes=5)

    def __init__(self, clock: Clock = utcnow, window: timedelta | None = None) -> None:
        self._clock = clock
        if window is not None:
            self.window = window
        self._versions: list[CredentialVersion] = []
        self._applied: dict[str, ApplyResult] = {}
        self._current: CredentialVersion | None = None
        self._pending_timeouts = 0
        self._fail_next: BackendError | None = None

    # -- clock ---------------------------------------------------------

    def now(self) -> datetime:
        return self._clock()

    # -- inspection ----------------------------------------------------

    @property
    def current_version(self) -> int | None:
        return None if self._current is None else self._current.version

    @property
    def history(self) -> tuple[CredentialVersion, ...]:
        return tuple(self._versions)

    def get_version(self, version: int) -> CredentialVersion:
        for record in self._versions:
            if record.version == version:
                return record
        raise NotFoundError(f"{self.name}: no such version {version}")

    def current(self) -> CredentialVersion | None:
        return self._current

    def is_revoked(self, version: int) -> bool:
        return self.get_version(version).revoked

    def verify(self, value: str, at: datetime | None = None) -> bool:
        """Return whether ``value`` is an accepted credential at ``at``."""
        moment = at if at is not None else self.now()
        for record in self._versions:
            if record.value != value:
                continue
            if record.revoked:
                continue
            if record.created_at <= moment and (
                record.expires_at is None or moment <= record.expires_at
            ):
                return True
        return False

    # -- value generation ----------------------------------------------

    def generate_value(self, step_id: str) -> str:
        return f"{self.value_prefix}-{step_id}-{secrets.token_urlsafe(12)}"

    # -- writes --------------------------------------------------------

    def seed(self, value: str | None = None) -> CredentialVersion:
        """Install a pre-existing credential (the state before a rotation)."""
        record = CredentialVersion(
            version=len(self._versions) + 1,
            value=value if value is not None else self.generate_value("seed"),
            created_at=self.now(),
            expires_at=None,
        )
        self._versions.append(record)
        self._current = record
        return record

    def apply(
        self,
        step,
        idempotency_key: str,
        value: str | None = None,
    ) -> ApplyResult:
        """Write a new credential value under ``idempotency_key``."""
        step_id = getattr(step, "step_id", str(step))

        if idempotency_key in self._applied:
            raise ConflictError(
                f"{self.name}: idempotency key already applied for {step_id}",
                result=self._applied[idempotency_key],
            )

        if self._fail_next is not None:
            error = self._fail_next
            self._fail_next = None
            raise error

        moment = self.now()
        previous = None if self._current is None else self._current.version
        record = CredentialVersion(
            version=len(self._versions) + 1,
            value=value if value is not None else self.generate_value(step_id),
            created_at=moment,
            expires_at=moment + self.window,
        )
        self._versions.append(record)
        self._current = record

        result = ApplyResult(current=record, previous_version=previous)
        self._applied[idempotency_key] = result

        if self._pending_timeouts > 0:
            self._pending_timeouts -= 1
            raise TransientError(
                f"{self.name}: timed out waiting for acknowledgement of {step_id}"
            )
        return result

    def expire(self, version: int) -> None:
        """Revoke a credential version so it no longer verifies."""
        self.get_version(version)
        self._set_revoked(version, True)

    def restore(self, version: int) -> CredentialVersion:
        """Make ``version`` current again and revoke anything newer."""
        target = self.get_version(version)
        for record in list(self._versions):
            if record.version > target.version and not record.revoked:
                self._set_revoked(record.version, True)
        if target.revoked:
            self._set_revoked(target.version, False)
        self._current = self.get_version(version)
        return self._current

    def drop_history(self, keep_from_version: int) -> list[int]:
        """Remove revoked versions older than ``keep_from_version``."""
        removed: list[int] = []
        kept: list[CredentialVersion] = []
        for record in self._versions:
            if record.version < keep_from_version and record.revoked:
                removed.append(record.version)
            else:
                kept.append(record)
        self._versions = kept
        return removed

    # -- fault injection ----------------------------------------------

    def inject_timeout_after_write(self, times: int = 1) -> None:
        """Make the next N applies raise a timeout after storing the value."""
        self._pending_timeouts += times

    def fail_next_apply(self, error: BackendError | None = None) -> None:
        """Make the next apply fail before writing anything."""
        self._fail_next = error if error is not None else BackendError(
            f"{self.name}: injected failure"
        )

    # -- internals -----------------------------------------------------

    def _set_revoked(self, version: int, revoked: bool) -> None:
        for index, record in enumerate(self._versions):
            if record.version == version:
                self._versions[index] = replace(record, revoked=revoked)
                if self._current is not None and self._current.version == version:
                    self._current = self._versions[index]
                return
