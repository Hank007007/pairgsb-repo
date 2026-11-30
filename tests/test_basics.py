from __future__ import annotations

import hashlib

from hashmigrate.config import Config
from hashmigrate.hashing import hash_password, check_password
from hashmigrate.policy import needs_rehash, record_failure, reset_all, should_lock
from hashmigrate.records import PasswordRecord, decode, encode


def make_config() -> Config:
    return Config.from_dict({"peppers": ["demo-pepper"], "active": 0})


def test_records_roundtrip_scrypt():
    record = PasswordRecord(
        scheme="scrypt",
        salt=bytes(range(16)),
        digest=b"\x01" * 32,
        n=16384,
        r=8,
        p=1,
        pv=0,
    )
    text = encode(record)
    parsed = decode(text)
    assert parsed is not None
    assert parsed.scheme == "scrypt"
    assert parsed.salt == record.salt
    assert parsed.digest == record.digest
    assert (parsed.n, parsed.r, parsed.p, parsed.pv) == (16384, 8, 1, 0)


def test_hash_password_verifies_with_check_password():
    config = make_config()
    record = hash_password("correct horse battery staple", config)
    assert record.scheme == config.scheme
    assert check_password(record, "correct horse battery staple", config)
    assert not check_password(record, "wrong password", config)


def test_needs_rehash_when_scheme_differs():
    config = make_config()
    record = PasswordRecord(
        scheme="sha256",
        salt=hashlib.sha256(b"salt").digest()[:16],
        digest=hashlib.sha256(b"digest").digest(),
    )
    assert needs_rehash(record, config) is True


def test_should_lock_after_five_failures():
    reset_all()
    for _ in range(4):
        assert record_failure("erin") is False
    assert record_failure("erin") is True
    assert should_lock("erin") is True
    reset_all()
