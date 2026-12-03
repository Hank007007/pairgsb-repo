"""Passphrase derivation tests."""

from __future__ import annotations

import base64

from slotmantle.slotfmt import passphrase as P


def _slot(salt: bytes = b"0123456789abcdef", **extra):
    slot = {"id": "ops-phrase", "type": "passphrase", "salt": base64.b64encode(salt).decode("ascii")}
    slot.update(extra)
    return slot


def test_derive_is_deterministic_for_the_same_slot():
    slot = _slot()
    first = P.derive("correct horse", slot)
    second = P.derive("correct horse", slot)
    assert first == second
    assert len(first) == P.DERIVED_KEY_LEN


def test_derive_without_kdf_section_uses_the_module_defaults():
    slot = _slot()
    explicit = _slot(kdf={"n": P.DEFAULT_N, "r": P.DEFAULT_R, "p": P.DEFAULT_P})
    assert P.derive("hunter2", slot) == P.derive("hunter2", explicit)


def test_derive_different_passphrases_differ():
    slot = _slot()
    assert P.derive("alpha", slot) != P.derive("beta", slot)


def test_derive_different_salts_differ():
    assert P.derive("alpha", _slot(b"aaaaaaaaaaaaaaaa")) != P.derive(
        "alpha", _slot(b"bbbbbbbbbbbbbbbb")
    )
