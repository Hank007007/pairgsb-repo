"""Small stdlib-only primitives shared by the slot formats.

The master key is a fixed-length value with a fixed leading marker.  Key
wrapping uses a deterministic HMAC-SHA256 keystream, which is sufficient for
this project's fake KMS and local passphrase slots.  Real deployments replace
the adapters with authenticated encryption from a KMS or a library.
"""

from __future__ import annotations

import hashlib
import hmac
import os

MASTER_KEY_MAGIC = b"SLM1"
MASTER_KEY_LEN = 32

_DOMAIN_SEPARATOR = b"slotmantle/keywrap/v1\x00"


def generate_master_key() -> bytes:
    """Return a fresh 32-byte master key carrying the format marker."""
    body_len = MASTER_KEY_LEN - len(MASTER_KEY_MAGIC)
    return MASTER_KEY_MAGIC + os.urandom(body_len)


def looks_like_master_key(key: bytes) -> bool:
    """True when *key* has the expected length and leading marker."""
    return (
        isinstance(key, (bytes, bytearray))
        and len(key) == MASTER_KEY_LEN
        and bytes(key[: len(MASTER_KEY_MAGIC)]) == MASTER_KEY_MAGIC
    )


def _keystream(key: bytes, length: int, domain: bytes) -> bytes:
    out = bytearray()
    counter = 0
    while len(out) < length:
        message = _DOMAIN_SEPARATOR + domain + counter.to_bytes(8, "big")
        out.extend(hmac.new(key, message, hashlib.sha256).digest())
        counter += 1
    return bytes(out[:length])


def stream_xor(key: bytes, data: bytes, *, domain: bytes) -> bytes:
    """XOR *data* with a keystream derived from *key* and *domain*."""
    if not key:
        raise ValueError("key must not be empty")
    payload = bytes(data)
    return bytes(a ^ b for a, b in zip(payload, _keystream(key, len(payload), domain)))


def wrap_key(kek: bytes, key: bytes) -> bytes:
    return stream_xor(kek, key, domain=b"wrap")


def unwrap_key(kek: bytes, wrapped: bytes) -> bytes:
    return stream_xor(kek, wrapped, domain=b"wrap")
