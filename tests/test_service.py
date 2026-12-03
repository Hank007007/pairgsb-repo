"""Tests for the login adapter."""

from __future__ import annotations

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring
from passreforge.login.policy import DEFAULT_POLICY, target_scrypt_params
from service.login import AccountRecord, InMemoryStore, LoginService


def _keyring() -> Keyring:
    return Keyring.from_mapping({"v1": "pepper-one"}, current="v1")


def _stored(password: str) -> str:
    keyring = _keyring()
    return hashformat.make_hash(
        password,
        target_scrypt_params(),
        hashformat.new_salt(),
        "v1",
        keyring.get("v1"),
    )


def _service() -> tuple[LoginService, InMemoryStore]:
    store = InMemoryStore([AccountRecord("alice", _stored("s3cret"))])
    return LoginService(store, _keyring(), DEFAULT_POLICY), store


def test_successful_login_returns_ok() -> None:
    service, _ = _service()

    response = service.login("alice", "s3cret")

    assert response.ok
    assert response.status == 200


def test_wrong_password_rejected() -> None:
    service, store = _service()

    response = service.login("alice", "wrong")

    assert not response.ok
    assert response.status == 401
    assert store.get("alice").failed_attempts == 1
