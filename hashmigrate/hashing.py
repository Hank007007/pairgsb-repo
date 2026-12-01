"""Digest computation and verification for every supported scheme."""

from __future__ import annotations

import hashlib
import hmac
import os

from .errors import PepperMissing
from .records import PasswordRecord


SALT_BYTES = 16
DUMMY_PASSWORD = "hashmigrate-dummy-password"
DUMMY_SALT = b"hashmigrate-dummy-salt"


def digest_material(password: str, pepper: bytes) -> bytes:
    """Peppered password material shared by every scheme."""
    return password.encode("utf-8") + pepper


def compute_digest(
    scheme: str,
    password: str,
    salt: bytes,
    pepper: bytes,
    *,
    n: int = 0,
    r: int = 0,
    p: int = 0,
    iterations: int = 0,
) -> bytes:
    material = digest_material(password, pepper)
    if scheme == "sha256":
        return hashlib.sha256(salt + material).digest()
    if scheme == "pbkdf2":
        return hashlib.pbkdf2_hmac(
            "sha256", material, salt, max(iterations, 1), dklen=32
        )
    return hashlib.scrypt(
        material,
        salt=salt,
        n=n,
        r=r,
        p=p,
        dklen=32,
    )


def _digest_for(record: PasswordRecord, password: str, pepper: bytes) -> bytes:
    return compute_digest(
        record.scheme,
        password,
        record.salt,
        pepper,
        n=record.n,
        r=record.r,
        p=record.p,
        iterations=record.iterations,
    )


def hash_password(password: str, config) -> PasswordRecord:
    """Produce a fresh record for ``password`` under the current policy."""
    salt = os.urandom(SALT_BYTES)
    pepper = config.active_pepper()
    record = PasswordRecord(
        scheme=config.scheme,
        salt=salt,
        digest=b"",
        n=config.scrypt_n,
        r=config.scrypt_r,
        p=config.scrypt_p,
        pv=config.active,
    )
    return PasswordRecord(
        scheme=record.scheme,
        salt=record.salt,
        digest=_digest_for(record, password, pepper),
        n=record.n,
        r=record.r,
        p=record.p,
        pv=record.pv,
    )


def check_password(record: PasswordRecord, password: str, config) -> bool:
    """Return whether ``password`` matches the stored ``record``."""
    if record.pv < 0 or record.pv >= len(config.peppers):
        raise PepperMissing(f"pepper version {record.pv} is not in the ring")
    pepper = config.peppers[record.pv]
    expected = _digest_for(record, password, pepper)
    return hmac.compare_digest(expected, record.digest)


def dummy_hash(config) -> bytes:
    """Run one same-cost hash over fixed inputs for timing equalization."""
    record = PasswordRecord(
        scheme=config.scheme,
        salt=DUMMY_SALT,
        digest=b"",
        n=config.scrypt_n,
        r=config.scrypt_r,
        p=config.scrypt_p,
        pv=config.active,
    )
    return _digest_for(record, DUMMY_PASSWORD, config.active_pepper())
