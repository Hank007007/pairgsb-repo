"""Key-management adapters used by KMS-backed slots.

The interfaces below are what the restore path depends on; the fakes are used
by tests and by the demo archive tool.
"""

from __future__ import annotations

import hashlib
import hmac
from typing import Dict, Protocol


class KMSKeyError(Exception):
    """A KMS adapter could not satisfy a wrap or unwrap request."""


class KMSAdapter(Protocol):
    """Wraps and unwraps a master key under a named KMS key."""

    def wrap(self, key_id: str, plaintext: bytes) -> bytes: ...

    def unwrap(self, key_id: str, ciphertext: bytes) -> bytes: ...

    def rotate(self, key_id: str) -> str: ...


class RecoveryKeyAdapter(Protocol):
    """Wraps a master key for a named recovery recipient."""

    def wrap_for(self, recipient: str, plaintext: bytes) -> bytes: ...

    def unwrap_for(self, recipient: str, ciphertext: bytes) -> bytes: ...


class FakeKMS:
    """In-memory KMS whose named keys are 32-byte random values."""

    def __init__(self) -> None:
        self._keys: Dict[str, bytes] = {}

    def _key(self, key_id: str) -> bytes:
        if key_id not in self._keys:
            raise KMSKeyError(f"unknown KMS key: {key_id}")
        return self._keys[key_id]

    def add_key(self, key_id: str, material: bytes | None = None) -> bytes:
        material = material if material is not None else hashlib.sha256(
            key_id.encode("utf-8")
        ).digest()
        self._keys[key_id] = bytes(material)
        return self._keys[key_id]

    def wrap(self, key_id: str, plaintext: bytes) -> bytes:
        key = self._key(key_id)
        stream = hmac.new(key, b"kms-wrap", hashlib.sha256).digest()
        return bytes(a ^ b for a, b in zip(plaintext, _expand(stream, len(plaintext))))

    def unwrap(self, key_id: str, ciphertext: bytes) -> bytes:
        return self.wrap(key_id, ciphertext)

    def rotate(self, key_id: str) -> str:
        self.add_key(key_id)
        return key_id


class FakeRecoveryKeys:
    """In-memory recovery recipients keyed by recipient name."""

    def __init__(self) -> None:
        self._keys: Dict[str, bytes] = {}

    def _key(self, recipient: str) -> bytes:
        if recipient not in self._keys:
            raise KMSKeyError(f"unknown recovery recipient: {recipient}")
        return self._keys[recipient]

    def add_recipient(self, recipient: str, material: bytes | None = None) -> bytes:
        material = material if material is not None else hashlib.sha256(
            ("recovery:" + recipient).encode("utf-8")
        ).digest()
        self._keys[recipient] = bytes(material)
        return self._keys[recipient]

    def wrap_for(self, recipient: str, plaintext: bytes) -> bytes:
        key = self._key(recipient)
        stream = hmac.new(key, b"recovery-wrap", hashlib.sha256).digest()
        return bytes(a ^ b for a, b in zip(plaintext, _expand(stream, len(plaintext))))

    def unwrap_for(self, recipient: str, ciphertext: bytes) -> bytes:
        return self.wrap_for(recipient, ciphertext)


def _expand(seed: bytes, length: int) -> bytes:
    out = bytearray()
    counter = 0
    while len(out) < length:
        out.extend(
            hmac.new(seed, counter.to_bytes(4, "big"), hashlib.sha256).digest()
        )
        counter += 1
    return bytes(out[:length])
