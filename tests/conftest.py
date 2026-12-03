"""Shared fixtures for the notchlog test suite."""

from __future__ import annotations

import pytest


class Collector:
    """In-memory stand-in for a TCP collector."""

    def __init__(self) -> None:
        self.chunks: list[bytes] = []

    def send(self, payload: bytes) -> None:
        self.chunks.append(payload)

    @property
    def lines(self) -> list[str]:
        data = b"".join(self.chunks).decode("utf-8")
        return data.splitlines()


@pytest.fixture()
def collector() -> Collector:
    return Collector()


@pytest.fixture()
def login_event() -> dict:
    return {
        "ts": 1767225600,
        "host": "web-01",
        "app": "portal",
        "severity": "info",
        "event": "auth",
        "msg": "login ok",
        "actor": "alice",
        "extra": {"src_ip": "10.0.0.5"},
    }
