"""Password verification entry point."""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring, PepperError
from passreforge.login import migrate as migrate_mod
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
    """Verify ``password`` against ``stored``.

    Returns an :class:`AuthResult` with one of the outcomes defined in
    ``hash-policy.md`` section 6. Malformed stored values and keyring/crypto
    failures are reported as ``format_error``/``internal_error`` rather than
    flattened into a password mismatch. On success ``needs_upgrade`` reports
    whether the login boundary must write a replacement value back.
    """
    policy = policy or policy_mod.DEFAULT_POLICY
    if keyring is None:
        raise ValueError("a keyring is required")
    try:
        parsed = hashformat.parse_hash(stored)
    except ValueError:
        return AuthResult(ok=False, outcome=Outcome.FORMAT_ERROR)

    try:
        pepper = keyring.get(parsed.key_id)
        actual = hashformat.derive(
            parsed.algo, parsed.params, parsed.salt, password, pepper
        )
    except PepperError:
        return AuthResult(ok=False, outcome=Outcome.INTERNAL_ERROR)
    except Exception:
        return AuthResult(ok=False, outcome=Outcome.INTERNAL_ERROR)

    if not hashformat.matches(parsed.digest, actual):
        return AuthResult(ok=False, outcome=Outcome.MISMATCH)

    try:
        needs_upgrade = migrate_mod.needs_rehash(parsed, policy, keyring)
    except Exception:
        return AuthResult(ok=False, outcome=Outcome.INTERNAL_ERROR)
    return AuthResult(
        ok=True, outcome=Outcome.OK, needs_upgrade=needs_upgrade
    )
