"""Shared fixtures for the gatecert test suite."""

from __future__ import annotations

import base64
import json

import pytest

from gatecert.ca import CA, issue_certificate

VALID_AFTER = 1_700_000_000
VALID_BEFORE = 1_700_003_600


@pytest.fixture
def ca() -> CA:
    return CA.from_private_bytes("test", bytes(range(32)))


@pytest.fixture
def ca_public_blob(ca: CA) -> bytes:
    return ca.public_key_blob


@pytest.fixture
def ca_blob_b64(ca: CA) -> str:
    return base64.b64encode(ca.public_key_blob).decode("ascii")


@pytest.fixture
def policy_file(tmp_path):
    def _write(document: dict, name: str = "host.json") -> str:
        path = tmp_path / name
        path.write_text(json.dumps(document), encoding="utf-8")
        return str(path)

    return _write


@pytest.fixture
def signed_cert(ca: CA):
    def _issue(
        key_id: str = "test-key",
        principals: list[str] | None = None,
        valid_after: int = VALID_AFTER,
        valid_before: int = VALID_BEFORE,
        **kwargs,
    ) -> bytes:
        if principals is None:
            principals = ["alice"]
        return issue_certificate(
            ca, key_id, principals, valid_after, valid_before, **kwargs
        )

    return _issue
