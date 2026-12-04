"""Shared fixtures for the actchain test suite."""

from __future__ import annotations

import pytest

from exchangectl import keyring
from exchangectl.policy import PolicyStore
from exchangectl.service import ExchangeService
from exchangectl.store import ReplayStore

from .data import POLICIES
from .helpers import mint_token


@pytest.fixture
def policies() -> PolicyStore:
    return PolicyStore(POLICIES)


@pytest.fixture
def service(policies: PolicyStore) -> ExchangeService:
    return ExchangeService(policies=policies, replay_store=ReplayStore())


@pytest.fixture
def mint():
    """Mint tokens signed by one of the trusted issuers."""
    return mint_token


@pytest.fixture
def signing_kid() -> str:
    kid, _secret = keyring.signing_key()
    return kid
