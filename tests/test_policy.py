"""Tests for policy and upgrade helpers."""

from __future__ import annotations

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring
from passreforge.login import migrate
from passreforge.login.policy import DEFAULT_POLICY, target_scrypt_params


def _keyring() -> Keyring:
    return Keyring.from_mapping({"v1": "pepper-one"}, current="v1")


def test_minimum_ok_accepts_target_parameters() -> None:
    assert DEFAULT_POLICY.minimum_ok(target_scrypt_params())


def test_minimum_ok_rejects_below_floor() -> None:
    assert not DEFAULT_POLICY.minimum_ok({"ln": 10, "r": 8, "p": 1})


def test_target_params_are_integers() -> None:
    params = target_scrypt_params()
    assert all(isinstance(value, int) for value in params.values())


def test_upgrade_produces_current_layout_value() -> None:
    keyring = _keyring()
    salt = hashformat.new_salt()
    parsed = hashformat.parse_hash(
        hashformat.make_hash(
            "pw", target_scrypt_params(), salt, "v1", keyring.get("v1")
        )
    )

    stored = migrate.upgrade(parsed, "pw", DEFAULT_POLICY, keyring)

    assert stored.split("$")[0] == hashformat.CURRENT_ALGO
    assert stored.split("$")[4] == "v1"
    reparsed = hashformat.parse_hash(stored)
    assert reparsed.params == target_scrypt_params()


def test_upgrade_value_verifies() -> None:
    keyring = _keyring()
    parsed = hashformat.parse_hash(
        hashformat.make_hash(
            "pw", target_scrypt_params(), hashformat.new_salt(), "v1", keyring.get("v1")
        )
    )

    stored = migrate.upgrade(parsed, "pw", DEFAULT_POLICY, keyring)
    reparsed = hashformat.parse_hash(stored)
    digest = hashformat.derive(
        reparsed.algo, reparsed.params, reparsed.salt, "pw", keyring.get("v1")
    )

    assert hashformat.matches(reparsed.digest, digest)
