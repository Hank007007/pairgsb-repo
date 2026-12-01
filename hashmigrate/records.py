"""Encoding and decoding of stored credential records."""

from __future__ import annotations

import base64
import binascii
from dataclasses import dataclass


SCHEMES = ("sha256", "pbkdf2", "scrypt")


@dataclass(frozen=True)
class PasswordRecord:
    scheme: str
    salt: bytes
    digest: bytes
    n: int = 0
    r: int = 0
    p: int = 0
    pv: int = 0
    iterations: int = 0

    def __str__(self) -> str:  # pragma: no cover - used by callers for logging
        return encode(self)


def _b64e(raw: bytes) -> str:
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode("ascii")


def _b64d(text: str) -> bytes:
    padding = "=" * (-len(text) % 4)
    return base64.urlsafe_b64decode(text + padding)


def _bytes_from(text: str) -> bytes:
    """Decode a field that may be URL-safe base64 or hex."""
    try:
        return bytes.fromhex(text)
    except (ValueError, binascii.Error):
        return _b64d(text)


def _positive_int(text: str) -> int:
    value = int(text)
    if value < 1:
        raise ValueError("expected a positive integer")
    return value


def _is_power_of_two(value: int) -> bool:
    return value >= 2 and (value & (value - 1)) == 0


def encode(record: PasswordRecord) -> str:
    """Serialize a record into the textual form stored on disk."""
    if record.scheme == "sha256":
        parts = [record.scheme, _b64e(record.salt), _b64e(record.digest)]
    elif record.scheme == "pbkdf2":
        parts = [
            record.scheme,
            _b64e(record.salt),
            str(record.iterations),
            _b64e(record.digest),
        ]
    else:
        parts = [
            record.scheme,
            _b64e(record.salt),
            str(record.n),
            str(record.r),
            str(record.p),
            str(record.pv),
            _b64e(record.digest),
        ]
    return "$".join(parts)


def decode(text: str):
    """Parse a stored record.

    Returns a :class:`PasswordRecord`, or ``None`` when the text cannot be
    parsed into a record.
    """
    try:
        parts = text.strip().split("$")
        scheme = parts[0]
        if scheme not in SCHEMES:
            return None

        if scheme == "sha256":
            if len(parts) != 3:
                return None
            salt = _bytes_from(parts[1])
            digest = _bytes_from(parts[2])
            if not salt or not digest:
                return None
            return PasswordRecord(scheme=scheme, salt=salt, digest=digest)

        if scheme == "pbkdf2":
            if len(parts) != 4:
                return None
            salt = _bytes_from(parts[1])
            iterations = _positive_int(parts[2])
            digest = _bytes_from(parts[3])
            if not salt or not digest:
                return None
            return PasswordRecord(
                scheme=scheme,
                salt=salt,
                digest=digest,
                iterations=iterations,
            )

        # scrypt: seven fields with pv, six fields for early pv-less records.
        if len(parts) not in (6, 7):
            return None
        salt = _bytes_from(parts[1])
        n = _positive_int(parts[2])
        r = _positive_int(parts[3])
        p = _positive_int(parts[4])
        if not _is_power_of_two(n):
            return None
        if len(parts) == 7:
            pv = int(parts[5])
            if pv < 0:
                return None
            digest = _bytes_from(parts[6])
        else:
            pv = 0
            digest = _bytes_from(parts[5])
        if not salt or not digest:
            return None
        return PasswordRecord(
            scheme=scheme,
            salt=salt,
            digest=digest,
            n=n,
            r=r,
            p=p,
            pv=pv,
        )
    except Exception:
        return None
