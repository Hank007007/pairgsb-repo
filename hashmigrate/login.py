"""Login entry point: verify a password and upgrade the record if needed."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Optional

from . import audit, policy
from .errors import PepperMissing
from .hashing import check_password, dummy_hash, hash_password
from .records import PasswordRecord


@dataclass(frozen=True)
class LoginResult:
    ok: bool
    reason: str
    record: Optional[PasswordRecord] = None


UNKNOWN_USER = "\x00unknown"


def _emit(path: Optional[str], username: str, reason: str, scheme: str) -> None:
    try:
        audit.write(path, audit.Record(user_id=username, reason=reason, scheme=scheme))
    except Exception:
        pass


def authenticate(store, username: str, password: str, config, audit_path: Optional[str] = None) -> LoginResult:
    """Verify ``password`` for ``username``.

    On success the stored record is upgraded in place when the policy asks for
    it.  ``config`` supplies the pepper ring and the signing policy.
    """
    record = store.load(username)
    if record is None:
        exists = store.raw(username) is not None
        audit_reason = "bad_password" if exists else "user_not_found"
        key = username if exists else UNKNOWN_USER
        if policy.should_lock(key):
            dummy_hash(config)
            _emit(audit_path, username, "locked", "none")
            return LoginResult(ok=False, reason="locked")
        dummy_hash(config)
        locked = policy.record_failure(key)
        if locked:
            _emit(audit_path, username, "locked", "none")
            return LoginResult(ok=False, reason="locked")
        _emit(audit_path, username, audit_reason, "none")
        return LoginResult(ok=False, reason="bad_password")

    key = username
    if policy.should_lock(key):
        dummy_hash(config)
        _emit(audit_path, username, "locked", record.scheme)
        return LoginResult(ok=False, reason="locked")

    try:
        ok = check_password(record, password, config)
    except PepperMissing:
        _emit(audit_path, username, "pepper_missing", record.scheme)
        return LoginResult(ok=False, reason="pepper_missing")

    if not ok:
        locked = policy.record_failure(key)
        if locked:
            _emit(audit_path, username, "locked", record.scheme)
            return LoginResult(ok=False, reason="locked")
        _emit(audit_path, username, "bad_password", record.scheme)
        return LoginResult(ok=False, reason="bad_password")

    policy.record_success(key)

    if policy.needs_rehash(record, config):
        fresh = hash_password(password, config)
        try:
            store.save(username, fresh)
        except OSError:
            _emit(audit_path, username, "rehash_failed", record.scheme)
            return LoginResult(ok=False, reason="rehash_failed")
        _emit(audit_path, username, "rehash_done", fresh.scheme)
        return LoginResult(ok=True, reason="login_ok", record=fresh)

    _emit(audit_path, username, "login_ok", record.scheme)
    return LoginResult(ok=True, reason="login_ok", record=record)
