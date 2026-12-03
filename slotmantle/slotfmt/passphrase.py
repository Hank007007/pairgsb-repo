"""Passphrase-based key derivation for passphrase slots."""

from __future__ import annotations

import base64
import hashlib
from typing import Any, Mapping

DEFAULT_N = 1 << 14
DEFAULT_R = 8
DEFAULT_P = 1

DERIVED_KEY_LEN = 32
ZERO_SALT_LEN = 16


class PassphraseError(Exception):
    """A passphrase slot cannot be used as written."""


def _scrypt_memory(n: int, r: int) -> int:
    return 128 * n * r * 2 + (1 << 20)


def derive(passphrase: str, slot: Mapping[str, Any]) -> bytes:
    """Derive the wrapping key for *slot* from *passphrase*."""
    kdf = slot.get("kdf")
    if isinstance(kdf, Mapping):
        n = int(kdf.get("n", DEFAULT_N))
        r = int(kdf.get("r", DEFAULT_R))
        p = int(kdf.get("p", DEFAULT_P))
    else:
        n, r, p = DEFAULT_N, DEFAULT_R, DEFAULT_P

    salt_text = slot.get("salt")
    try:
        salt = base64.b64decode(str(salt_text), validate=True)
    except Exception:
        salt = b"\x00" * ZERO_SALT_LEN

    return hashlib.scrypt(
        passphrase.encode("utf-8"),
        salt=salt,
        n=n,
        r=r,
        p=p,
        dklen=DERIVED_KEY_LEN,
        maxmem=_scrypt_memory(n, r),
    )
