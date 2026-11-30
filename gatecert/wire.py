"""Low-level encoding helpers for the SSH certificate wire format.

The certificate body follows the field layout of OpenSSH certificate keys:
a sequence of length-prefixed strings and big-endian integers.  Only the
primitives needed by gatecert live here so that the rest of the package can
work with plain Python objects.
"""

from __future__ import annotations

import struct
from typing import Union

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey

ED25519_KEY_TYPE = "ssh-ed25519"
CERT_KEY_TYPE = "ssh-ed25519-cert-v01@openssh.com"
USER_CERT = 1
HOST_CERT = 2


class WireError(ValueError):
    """Raised when a buffer does not contain a well-formed wire value."""


def u32(value: int) -> bytes:
    return struct.pack(">I", value & 0xFFFFFFFF)


def u64(value: int) -> bytes:
    return struct.pack(">Q", value & 0xFFFFFFFFFFFFFFFF)


def string(value: bytes) -> bytes:
    return u32(len(value)) + value


def text(value: str) -> bytes:
    return string(value.encode("utf-8"))


class Reader:
    """Cursor over a length-prefixed structure."""

    def __init__(self, data: bytes) -> None:
        self._data = data
        self._pos = 0

    @property
    def position(self) -> int:
        return self._pos

    @property
    def remaining(self) -> int:
        return len(self._data) - self._pos

    def _take(self, size: int) -> bytes:
        if size < 0 or self._pos + size > len(self._data):
            raise WireError("truncated certificate field")
        chunk = self._data[self._pos : self._pos + size]
        self._pos += size
        return chunk

    def read_u32(self) -> int:
        return struct.unpack(">I", self._take(4))[0]

    def read_u64(self) -> int:
        return struct.unpack(">Q", self._take(8))[0]

    def read_bytes(self) -> bytes:
        return self._take(self.read_u32())

    def read_text(self) -> str:
        try:
            return self.read_bytes().decode("utf-8")
        except UnicodeDecodeError as exc:
            raise WireError("invalid UTF-8 in certificate field") from exc

    def read_string_list(self) -> list[str]:
        values = []
        for _ in range(self.read_u32()):
            values.append(self.read_text())
        return values

    def read_options(self) -> list[tuple[str, bytes]]:
        pairs = []
        for _ in range(self.read_u32()):
            pairs.append((self.read_text(), self.read_bytes()))
        return pairs


def encode_ed25519_public_key(key: Union[Ed25519PublicKey, bytes]) -> bytes:
    if isinstance(key, (bytes, bytearray)):
        raw = bytes(key)
    else:
        from cryptography.hazmat.primitives import serialization

        raw = key.public_bytes(
            serialization.Encoding.Raw, serialization.PublicFormat.Raw
        )
    if len(raw) != 32:
        raise WireError("ed25519 public keys are 32 bytes")
    return text(ED25519_KEY_TYPE) + string(raw)


def decode_ed25519_public_key(blob: bytes) -> Ed25519PublicKey:
    reader = Reader(blob)
    if reader.read_text() != ED25519_KEY_TYPE:
        raise WireError("unsupported signature key type")
    raw = reader.read_bytes()
    if len(raw) != 32 or reader.remaining:
        raise WireError("malformed ed25519 public key")
    return Ed25519PublicKey.from_public_bytes(raw)
