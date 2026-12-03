"""Tests for the pepper keyring."""

from __future__ import annotations

import pytest

from passreforge.hashfmt.pepper import Keyring


def test_from_mapping_roundtrip() -> None:
    keyring = Keyring.from_mapping({"v1": "one", "v2": "two"}, current="v2")

    assert keyring.get("v1") == b"one"
    assert keyring.get("v2") == b"two"
    assert keyring.current == "v2"


def test_rotate_moves_current() -> None:
    keyring = Keyring.from_mapping({"v1": "one"}, current="v1")

    keyring.rotate("v2", b"two")

    assert keyring.current == "v2"
    assert keyring.versions() == ("v1", "v2")


def test_add_rejects_empty_version() -> None:
    keyring = Keyring()
    with pytest.raises(ValueError):
        keyring.add("", b"secret")


def test_from_mapping_rejects_unknown_current() -> None:
    with pytest.raises(ValueError):
        Keyring.from_mapping({"v1": "one"}, current="v9")
