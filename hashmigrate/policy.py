"""Rehash decisions and failure bookkeeping."""

from __future__ import annotations

import time

from .records import PasswordRecord


MIN_N = 16384
MIN_R = 8
MIN_P = 1
MIN_SALT = 16

MAX_FAILURES = 5
LOCK_SECONDS = 900

_FAILS: dict[str, int] = {}
_LOCKED_UNTIL: dict[str, float] = {}


def meets_floor(record: PasswordRecord) -> bool:
    """Return whether the record's parameters satisfy the policy floor."""
    return (
        record.n >= MIN_N
        and record.r >= MIN_R
        and record.p >= MIN_P
        and record.n > 0
        and (record.n & (record.n - 1)) == 0
        and len(record.salt) >= MIN_SALT
    )


def needs_rehash(record: PasswordRecord, config) -> bool:
    """Return whether ``record`` should be re-signed under the current policy."""
    if record.scheme != getattr(config, "scheme", "scrypt"):
        return True
    if not meets_floor(record):
        return True
    if record.pv != getattr(config, "active", 0):
        return True
    return False


def fail_count(username: str) -> int:
    return _FAILS.get(username, 0)


def is_locked(username: str, now: float | None = None) -> bool:
    until = _LOCKED_UNTIL.get(username)
    if until is None:
        return False
    return (time.time() if now is None else now) < until


def locked_until(username: str) -> float | None:
    return _LOCKED_UNTIL.get(username)


def should_lock(username: str, now: float | None = None) -> bool:
    """Return whether ``username`` is currently in the lock window."""
    until = _LOCKED_UNTIL.get(username)
    if until is None:
        return False
    return (time.time() if now is None else now) < until


def record_failure(username: str, now: float | None = None) -> bool:
    """Count one failed attempt; return whether the account is now locked."""
    stamp = time.time() if now is None else now
    count = _FAILS.get(username, 0) + 1
    _FAILS[username] = count
    if count >= MAX_FAILURES:
        _LOCKED_UNTIL[username] = stamp + LOCK_SECONDS
        return True
    return False


def record_success(username: str) -> None:
    _FAILS.pop(username, None)
    _LOCKED_UNTIL.pop(username, None)


def reset_all() -> None:
    _FAILS.clear()
    _LOCKED_UNTIL.clear()
