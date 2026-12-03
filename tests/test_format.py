"""Tests for stored-hash parsing and serialization."""

from __future__ import annotations

import pytest

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring


@pytest.fixture()
def keyring() -> Keyring:
    return Keyring.from_mapping({"v1": "pepper-one"}, current="v1")


def test_current_scrypt_roundtrip(keyring: Keyring) -> None:
    params = {"ln": 15, "r": 8, "p": 1}
    salt = hashformat.new_salt()
    digest = hashformat.derive(hashformat.CURRENT_ALGO, params, salt, "pw", b"pepper-one")
    parsed = hashformat.Parsed(
        algo=hashformat.CURRENT_ALGO, params=params, salt=salt, digest=digest
    )

    stored = hashformat.serialize(parsed, "v1")

    assert stored.startswith("scrypt$15:8:1$")
    assert stored.count("$") == 4


def test_parse_returns_fields() -> None:
    stored = "scrypt$15:8:1$c2FsdA==$ZGlnZXN0$v1"

    parsed = hashformat.parse_hash(stored)

    assert parsed.algo == hashformat.CURRENT_ALGO
    assert parsed.params == {"ln": 15, "r": 8, "p": 1}
    assert parsed.salt == b"salt"
    assert parsed.digest == b"digest"


def test_parse_rejects_unknown_algorithm() -> None:
    with pytest.raises(ValueError):
        hashformat.parse_hash("bcrypt$10$c2FsdA==$ZGlnZXN0")


def test_matches_is_true_for_equal_digests() -> None:
    assert hashformat.matches(b"abc", b"abc")
    assert not hashformat.matches(b"abc", b"abd")


def test_make_hash_shape(keyring: Keyring) -> None:
    stored = hashformat.make_hash(
        "correct horse",
        {"ln": 15, "r": 8, "p": 1},
        hashformat.new_salt(),
        "v1",
        keyring.get("v1"),
    )

    assert stored.split("$")[0] == "scrypt"
    assert stored.split("$")[4] == "v1"


def test_derive_legacy_algorithm() -> None:
    params = {"iterations": 200_000}
    salt = b"0123456789abcdef"
    digest = hashformat.derive(
        hashformat.LEGACY_ALGO, params, salt, "pw", b"pepper-one"
    )

    assert len(digest) == hashformat.DEFAULT_DKLEN
    assert digest == hashformat.derive(
        hashformat.LEGACY_ALGO, params, salt, "pw", b"pepper-one"
    )
