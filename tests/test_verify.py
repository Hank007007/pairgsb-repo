"""Tests for the verification entry point."""

from __future__ import annotations

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring
from passreforge.login.policy import DEFAULT_POLICY, target_scrypt_params
from passreforge.login.verify import Outcome, verify_password


def _keyring() -> Keyring:
    return Keyring.from_mapping({"v1": "pepper-one"}, current="v1")


def _stored(password: str) -> str:
    keyring = _keyring()
    return hashformat.make_hash(
        password,
        target_scrypt_params(),
        hashformat.new_salt(),
        "v1",
        keyring.get("v1"),
    )


def test_correct_password_verifies() -> None:
    result = verify_password(_stored("s3cret"), "s3cret", DEFAULT_POLICY, _keyring())

    assert result.ok
    assert result.outcome is Outcome.OK


def test_wrong_password_is_mismatch() -> None:
    result = verify_password(_stored("s3cret"), "wrong", DEFAULT_POLICY, _keyring())

    assert not result.ok
    assert result.outcome is Outcome.MISMATCH
