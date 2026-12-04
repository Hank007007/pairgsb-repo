"""Login adapter: verification outcome, failed-attempt accounting and storage."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring
from passreforge.login import migrate as login_migrate
from passreforge.login import policy as policy_mod
from passreforge.login.verify import Outcome, verify_password


@dataclass
class AccountRecord:
    username: str
    stored_hash: str
    failed_attempts: int = 0
    locked: bool = False


class AccountStore(Protocol):
    def get(self, username: str) -> AccountRecord | None: ...

    def save_hash(self, username: str, stored_hash: str) -> None: ...

    def set_failed_attempts(self, username: str, attempts: int) -> None: ...


@dataclass(frozen=True)
class LoginResponse:
    """What the caller of the login endpoint sees."""

    ok: bool
    status: int
    reason: str
    upgraded: bool = False


class InMemoryStore:
    """Small reference store used by callers and tests."""

    def __init__(self, records: list[AccountRecord] | None = None) -> None:
        self._records = {record.username: record for record in records or []}
        self.writes: list[tuple[str, str]] = []

    def get(self, username: str) -> AccountRecord | None:
        return self._records.get(username)

    def save_hash(self, username: str, stored_hash: str) -> None:
        record = self._records[username]
        record.stored_hash = stored_hash
        self.writes.append((username, stored_hash))

    def set_failed_attempts(self, username: str, attempts: int) -> None:
        self._records[username].failed_attempts = attempts

    def add(self, record: AccountRecord) -> None:
        self._records[record.username] = record


class LoginService:
    """Turns a password check into an HTTP-shaped login outcome."""

    def __init__(
        self,
        store: AccountStore,
        keyring: Keyring,
        policy: policy_mod.Policy | None = None,
    ) -> None:
        self.store = store
        self.keyring = keyring
        self.policy = policy or policy_mod.DEFAULT_POLICY

    def login(self, username: str, password: str) -> LoginResponse:
        record = self.store.get(username)
        if record is None:
            return LoginResponse(ok=False, status=401, reason="invalid_credentials")
        if record.locked:
            return LoginResponse(ok=False, status=423, reason="account_locked")

        result = verify_password(record.stored_hash, password, self.policy, self.keyring)

        if result.outcome is Outcome.MISMATCH:
            self.store.set_failed_attempts(username, record.failed_attempts + 1)
            return LoginResponse(ok=False, status=401, reason="invalid_credentials")

        if not result.ok:
            return LoginResponse(
                ok=False, status=500, reason=result.outcome.value
            )

        self.store.set_failed_attempts(username, 0)

        if result.needs_upgrade:
            parsed = hashformat.parse_hash(record.stored_hash)
            replacement = login_migrate.upgrade(
                parsed, password, self.policy, self.keyring
            )
            self.store.save_hash(username, replacement)
            return LoginResponse(
                ok=True, status=200, reason="ok", upgraded=True
            )

        return LoginResponse(ok=True, status=200, reason="ok")
