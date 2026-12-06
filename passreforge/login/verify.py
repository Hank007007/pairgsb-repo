"""Password verification entry point."""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring
from passreforge.login import migrate
from passreforge.login import policy as policy_mod

# The maximum ln accepted by the scrypt layer of the standard library.
MAX_LN = 20


class Outcome(str, Enum):
    """Result category of a verification attempt."""

    OK = "ok"
    MISMATCH = "mismatch"
    FORMAT_ERROR = "format_error"
    INTERNAL_ERROR = "internal_error"


@dataclass(frozen=True)
class AuthResult:
    """Outcome of verifying a candidate password against a stored value."""

    ok: bool
    outcome: Outcome
    needs_upgrade: bool = False
    upgraded: str | None = None

    @property
    def is_password_failure(self) -> bool:
        """Whether this result counts as a failed login attempt."""
        return self.outcome is Outcome.MISMATCH


def verify_password(
    stored: str,
    password: str,
    policy: policy_mod.Policy | None = None,
    keyring: Keyring | None = None,
) -> AuthResult:
    """Verify ``password`` against ``stored``."""
    policy = policy or policy_mod.DEFAULT_POLICY
    if keyring is None:
        raise ValueError("a keyring is required")
    try:
        parsed = hashformat.parse_hash(stored)
    except ValueError:
        return AuthResult(ok=False, outcome=Outcome.FORMAT_ERROR)
    try:
        if parsed.algo == hashformat.CURRENT_ALGO and parsed.params["ln"] > MAX_LN:
            return AuthResult(ok=False, outcome=Outcome.INTERNAL_ERROR)
        pepper = keyring.get(parsed.key_id)
        actual = hashformat.derive(
            parsed.algo, parsed.params, parsed.salt, password, pepper
        )
    except Exception:
        return AuthResult(ok=False, outcome=Outcome.INTERNAL_ERROR)
    if not hashformat.matches(parsed.digest, actual):
        return AuthResult(ok=False, outcome=Outcome.MISMATCH)
    needs_upgrade = migrate.needs_rehash(parsed, policy, keyring)
    upgraded = (
        migrate.upgrade(parsed, password, policy, keyring) if needs_upgrade else None
    )
    return AuthResult(
        ok=True,
        outcome=Outcome.OK,
        needs_upgrade=needs_upgrade,
        upgraded=upgraded,
    )
