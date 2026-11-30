"""Login entry point: verify a password and upgrade the record if needed."""

from __future__ import annotations

import time
from dataclasses import dataclass
from typing import Optional

from . import audit, policy
from .hashing import check_password, hash_password
from .records import PasswordRecord


LOCK_AFTER = 5
LOCK_SECONDS = 900

_FAILS: dict[str, int] = {}
_LOCKED_UNTIL: dict[str, float] = {}


@dataclass(frozen=True)
class LoginResult:
    ok: bool
    reason: str
    record: Optional[PasswordRecord] = None


def _fail_count(username: str) -> int:
    return _FAILS.get(username, 0)


def _is_locked(username: str, now: float) -> bool:
    until = _LOCKED_UNTIL.get(username)
    return until is not None and now < until


def _note_failure(username: str, now: float) -> None:
    count = _FAILS.get(username, 0) + 1
    _FAILS[username] = count
    if count >= LOCK_AFTER:
        _LOCKED_UNTIL[username] = now + LOCK_SECONDS


def _clear(username: str) -> None:
    _FAILS.pop(username, None)
    _LOCKED_UNTIL.pop(username, None)


def _emit(path: Optional[str], username: str, reason: str, scheme: str, detail: Optional[str]) -> None:
    try:
        audit.write(path, audit.Record(user_id=username, reason=reason, scheme=scheme, detail=detail))
    except Exception:
        pass


def authenticate(store, username: str, password: str, config, audit_path: Optional[str] = None) -> LoginResult:
    """Verify ``password`` for ``username``.

    On success the stored record is upgraded in place when the policy asks for
    it.  ``config`` supplies the pepper ring and the signing policy.
    """
    now = time.time()

    record = store.load(username)
    if record is None:
        _emit(audit_path, username, "user_not_found", "none", None)
        return LoginResult(ok=False, reason="user_not_found")

    if _is_locked(username, now):
        # Keep the shared policy view in the loop for the log line.
        policy.should_lock(username, now)
        _emit(audit_path, username, "locked", record.scheme, str(record))
        return LoginResult(ok=False, reason="locked")

    ok = check_password(record, password, config)

    if not ok:
        _note_failure(username, now)
        policy.record_failure(username)
        if _fail_count(username) >= LOCK_AFTER:
            _emit(audit_path, username, "locked", record.scheme, str(record))
            return LoginResult(ok=False, reason="locked")
        _emit(audit_path, username, "bad_password", record.scheme, str(record))
        return LoginResult(ok=False, reason="bad_password")

    _clear(username)
    policy.record_success(username)

    if policy.needs_rehash(record, config):
        fresh = hash_password(password, config)
        try:
            store.save(username, fresh)
        except OSError:
            pass
        _emit(audit_path, username, "rehash_done", fresh.scheme, str(fresh))
        return LoginResult(ok=True, reason="login_ok", record=fresh)

    _emit(audit_path, username, "login_ok", record.scheme, str(record))
    return LoginResult(ok=True, reason="login_ok", record=record)
