"""Shared fixtures for the chainmint test suite."""

from __future__ import annotations

import pytest

from chainmint.cache import IntrospectionCache, RevocationList
from chainmint.exchange import ExchangeService
from chainmint.models import ExchangeConfig
from chainmint.tokens import TokenInspector, TokenSigner
from helpers import FakeClock

SIGNING_KEY = b"test-signing-key-0123456789"


@pytest.fixture
def clock() -> FakeClock:
    return FakeClock()


@pytest.fixture
def signer() -> TokenSigner:
    return TokenSigner(SIGNING_KEY, issuer="https://chainmint.internal")


@pytest.fixture
def config() -> ExchangeConfig:
    return ExchangeConfig()


@pytest.fixture
def revocations() -> RevocationList:
    return RevocationList()


@pytest.fixture
def service(config, signer, revocations, clock) -> ExchangeService:
    inspector = TokenInspector(signer, revocations, clock=clock)
    cache = IntrospectionCache(ttl=config.cache_ttl, clock=clock)
    return ExchangeService(
        config=config,
        signer=signer,
        inspector=inspector,
        cache=cache,
        revocations=revocations,
        clock=clock,
    )
