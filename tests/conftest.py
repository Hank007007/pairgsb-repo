"""Shared test helpers."""

from __future__ import annotations

import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from rotorch.backends import (  # noqa: E402
    ApiKeyBackend,
    DatabaseBackend,
    ObjectStoreBackend,
    WebhookBackend,
)


class FakeClock:
    """A controllable clock for window-boundary tests."""

    def __init__(self, start: datetime | None = None) -> None:
        self._now = start or datetime(2024, 6, 1, 12, 0, 0, tzinfo=timezone.utc)

    def __call__(self) -> datetime:
        return self._now

    def advance(self, delta: timedelta) -> datetime:
        self._now = self._now + delta
        return self._now


@pytest.fixture
def clock() -> FakeClock:
    return FakeClock()


@pytest.fixture
def database(clock):
    backend = DatabaseBackend(clock=clock)
    backend.seed("db-old-password")
    return backend


@pytest.fixture
def objectstore(clock):
    backend = ObjectStoreBackend(clock=clock)
    backend.seed("OLDKEY/oldsecret")
    return backend


@pytest.fixture
def webhook(clock):
    backend = WebhookBackend(clock=clock)
    backend.seed("whsec_old")
    return backend


@pytest.fixture
def apikey(clock):
    backend = ApiKeyBackend(clock=clock)
    backend.seed("sk_old")
    return backend
