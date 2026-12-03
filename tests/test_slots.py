"""Slot parsing and ordering tests."""

from __future__ import annotations

import pytest

from slotmantle.slotfmt import slots as S


def test_parse_slot_keeps_the_core_fields():
    raw = {
        "id": "daily-kms",
        "type": "kms",
        "ciphertext": "QUJDRA==",
    }
    slot = S.parse_slot(raw)
    assert slot["id"] == "daily-kms"
    assert slot["type"] == "kms"
    assert slot["ciphertext"] == "QUJDRA=="


def test_parse_slot_rejects_a_missing_id():
    with pytest.raises(S.SlotFormatError):
        S.parse_slot({"type": "kms"})


def test_parse_slot_rejects_an_entry_without_a_type():
    with pytest.raises(S.SlotFormatError):
        S.parse_slot({"id": "x"})


def test_collect_indexes_slots_by_id():
    raw = [
        {"id": "alpha", "type": "kms", "ciphertext": "AAAA"},
        {"id": "beta", "type": "recovery", "ciphertext": "BBBB"},
    ]
    collected = S.collect(raw)
    assert list(collected) == ["alpha", "beta"]
    assert collected["beta"]["type"] == "recovery"


def test_select_for_unwrap_returns_every_slot():
    raw = [
        {"id": "alpha", "type": "kms", "ciphertext": "AAAA"},
        {"id": "beta", "type": "passphrase", "ciphertext": "BBBB"},
    ]
    ordered = S.select_for_unwrap(raw)
    assert sorted(slot["id"] for slot in ordered) == ["alpha", "beta"]


def test_select_for_unwrap_keeps_automatic_slots_before_passphrase_slots():
    raw = [
        {"id": "phrase", "type": "passphrase", "ciphertext": "BBBB"},
        {"id": "vault", "type": "kms", "ciphertext": "AAAA"},
        {"id": "escrow", "type": "recovery", "ciphertext": "CCCC"},
    ]
    ordered = [slot["id"] for slot in S.select_for_unwrap(raw)]
    assert ordered == ["vault", "escrow", "phrase"]
