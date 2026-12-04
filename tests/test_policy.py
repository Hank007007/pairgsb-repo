"""Tests for policy parsing and reload versioning."""

from __future__ import annotations

import pytest

from exchangectl.errors import PolicyError, UnknownClient
from exchangectl.policy import PolicyStore, load_policy

from .data import POLICIES


def test_load_policy_reads_every_field():
    policy = load_policy("deploy-bot", POLICIES["deploy-bot"])
    assert policy.max_ttl == 600
    assert policy.require_actor is True
    assert "https://build.internal" in policy.allowed_audiences
    assert "build:read" in policy.allowed_scopes
    assert policy.allowed_subject_issuers == ("https://ci.internal",)


def test_policy_store_exposes_initial_version_and_entries():
    store = PolicyStore(POLICIES)
    assert store.version == 1
    assert store.get("release-runner").max_ttl == 300


def test_reload_bumps_version():
    store = PolicyStore(POLICIES)
    first = store.version
    second = store.reload(dict(POLICIES))
    assert second == first + 1
    assert store.version == second


def test_non_positive_max_ttl_is_rejected():
    with pytest.raises(PolicyError):
        load_policy("bad", {"max_ttl": 0})


def test_unknown_client_raises():
    store = PolicyStore(POLICIES)
    with pytest.raises(UnknownClient):
        store.get("absent")
