"""Regression tests for the login flows reported from production."""

from __future__ import annotations

import base64

import pytest

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring, PepperError
from passreforge.login import migrate
from passreforge.login.policy import DEFAULT_POLICY, target_scrypt_params
from passreforge.login.verify import Outcome, verify_password
from service.login import AccountRecord, InMemoryStore, LoginService

PASSWORD = "s3cret"


def _b64(raw: bytes) -> str:
    return base64.b64encode(raw).decode("ascii")


def _legacy_stored(
    password: str, key_id: str, pepper: bytes, iterations: int = 200_000
) -> str:
    salt = hashformat.new_salt()
    params = {"iterations": iterations}
    digest = hashformat.derive(hashformat.LEGACY_ALGO, params, salt, password, pepper)
    return f"pbkdf2_sha256${iterations}${_b64(salt)}${key_id}:{_b64(digest)}"


def _scrypt_stored(
    password: str,
    key_id: str,
    pepper: bytes,
    params: dict[str, int] | None = None,
) -> str:
    params = params or target_scrypt_params()
    salt = hashformat.new_salt()
    digest = hashformat.derive(hashformat.CURRENT_ALGO, params, salt, password, pepper)
    cost = f"{params['ln']}:{params['r']}:{params['p']}"
    return f"scrypt${cost}${_b64(salt)}${_b64(digest)}${key_id}"


def _service(stored: str, keyring: Keyring) -> tuple[LoginService, InMemoryStore]:
    store = InMemoryStore([AccountRecord("alice", stored)])
    return LoginService(store, keyring, DEFAULT_POLICY), store


def test_parse_legacy_layout() -> None:
    stored = _legacy_stored(PASSWORD, "v1", b"pepper-one")

    parsed = hashformat.parse_hash(stored)

    assert parsed.algo == hashformat.LEGACY_ALGO
    assert parsed.params == {"iterations": 200_000}
    assert parsed.key_id == "v1"


def test_legacy_account_can_log_in_and_is_upgraded() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    service, store = _service(_legacy_stored(PASSWORD, "v1", b"pepper-one"), keyring)

    response = service.login("alice", PASSWORD)

    assert response.ok
    assert response.status == 200
    assert len(store.writes) == 1
    rewritten = hashformat.parse_hash(store.get("alice").stored_hash)
    assert rewritten.algo == hashformat.CURRENT_ALGO
    assert rewritten.params == target_scrypt_params()

    assert service.login("alice", PASSWORD).ok
    assert len(store.writes) == 1


def test_legacy_wrong_password_is_mismatch() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = _legacy_stored(PASSWORD, "v1", b"pepper-one")

    result = verify_password(stored, "wrong", DEFAULT_POLICY, keyring)

    assert result.outcome is Outcome.MISMATCH
    assert result.is_password_failure


def test_rotation_keeps_old_records_verifiable() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = _scrypt_stored(PASSWORD, "v1", keyring.get("v1"))
    keyring.rotate("v2", b"pepper-two")

    result = verify_password(stored, PASSWORD, DEFAULT_POLICY, keyring)

    assert result.ok
    assert result.outcome is Outcome.OK
    assert result.needs_upgrade


def test_login_after_rotation_rewrites_with_current_key() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = _scrypt_stored(PASSWORD, "v1", keyring.get("v1"))
    keyring.rotate("v2", b"pepper-two")
    service, store = _service(stored, keyring)

    response = service.login("alice", PASSWORD)

    assert response.ok
    assert len(store.writes) == 1
    rewritten = hashformat.parse_hash(store.get("alice").stored_hash)
    assert rewritten.key_id == "v2"

    assert service.login("alice", PASSWORD).ok
    assert len(store.writes) == 1


def test_malformed_stored_hash_is_not_a_password_failure() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")

    result = verify_password("not-a-hash", PASSWORD, DEFAULT_POLICY, keyring)

    assert result.outcome is Outcome.FORMAT_ERROR
    assert not result.is_password_failure


def test_malformed_record_returns_5xx_and_keeps_counter() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    service, store = _service("not-a-hash", keyring)

    response = service.login("alice", PASSWORD)

    assert not response.ok
    assert 500 <= response.status < 600
    assert store.get("alice").failed_attempts == 0
    assert store.writes == []


def test_unknown_key_id_is_internal_error() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = _scrypt_stored(PASSWORD, "v9", b"pepper-nine")

    result = verify_password(stored, PASSWORD, DEFAULT_POLICY, keyring)

    assert result.outcome is Outcome.INTERNAL_ERROR
    assert not result.is_password_failure


def test_unknown_key_id_returns_5xx_and_keeps_counter() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    service, store = _service(_scrypt_stored(PASSWORD, "v9", b"pepper-nine"), keyring)

    response = service.login("alice", PASSWORD)

    assert not response.ok
    assert 500 <= response.status < 600
    assert store.get("alice").failed_attempts == 0


def test_keyring_get_never_falls_back_to_current() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")

    with pytest.raises(PepperError):
        keyring.get("v9")
    with pytest.raises(PepperError):
        keyring.get(None)


def test_below_floor_record_is_rewritten_once() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    weak = _scrypt_stored(PASSWORD, "v1", keyring.get("v1"), {"ln": 10, "r": 8, "p": 1})
    service, store = _service(weak, keyring)

    response = service.login("alice", PASSWORD)

    assert response.ok
    assert len(store.writes) == 1
    rewritten = hashformat.parse_hash(store.get("alice").stored_hash)
    assert rewritten.params == target_scrypt_params()

    assert service.login("alice", PASSWORD).ok
    assert len(store.writes) == 1


def test_needs_rehash_false_for_current_params_and_key() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = hashformat.make_hash(
        PASSWORD, target_scrypt_params(), hashformat.new_salt(), "v1", keyring.get("v1")
    )
    parsed = hashformat.parse_hash(stored)

    assert not migrate.needs_rehash(parsed, DEFAULT_POLICY, keyring)


def test_needs_rehash_true_for_non_current_key_id() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = hashformat.make_hash(
        PASSWORD, target_scrypt_params(), hashformat.new_salt(), "v1", keyring.get("v1")
    )
    parsed = hashformat.parse_hash(stored)
    keyring.rotate("v2", b"pepper-two")

    assert migrate.needs_rehash(parsed, DEFAULT_POLICY, keyring)


def test_successful_login_resets_failed_attempts() -> None:
    keyring = Keyring.from_mapping({"v1": "pepper-one"}, current="v1")
    stored = hashformat.make_hash(
        PASSWORD, target_scrypt_params(), hashformat.new_salt(), "v1", keyring.get("v1")
    )
    service, store = _service(stored, keyring)

    service.login("alice", "wrong")
    assert store.get("alice").failed_attempts == 1
    service.login("alice", PASSWORD)
    assert store.get("alice").failed_attempts == 0
