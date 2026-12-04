"""Upgrade decisions and replacement hash generation."""

from __future__ import annotations

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.format import Parsed
from passreforge.hashfmt.pepper import Keyring
from passreforge.login import policy as policy_mod


def needs_rehash(parsed: Parsed, policy: policy_mod.Policy, keyring: Keyring) -> bool:
    """Return whether the stored value should be replaced after a login.

    Replacement is required exactly when one of the hash-policy.md 5.1
    conditions holds: the parameters are below the floor (compared
    numerically), the recorded pepper key id is not the current one, or the
    value is not in the current layout. A value already produced with the
    current parameters, current key id and current layout is stable across
    successive logins.
    """
    if parsed.algo != hashformat.CURRENT_ALGO:
        return True
    if not policy.minimum_ok(parsed.params):
        return True
    if parsed.key_id != keyring.current:
        return True
    return False


def upgrade(
    parsed: Parsed,
    password: str,
    policy: policy_mod.Policy,
    keyring: Keyring,
    *,
    salt: bytes | None = None,
) -> str:
    """Produce a current-layout replacement value for ``password``."""
    params = policy_mod.target_scrypt_params(policy)
    new_salt = salt if salt is not None else hashformat.new_salt()
    pepper = keyring.get(keyring.current)
    return hashformat.make_hash(
        password,
        params,
        new_salt,
        keyring.current,
        pepper,
        algo=hashformat.CURRENT_ALGO,
    )
