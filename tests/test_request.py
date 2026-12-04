"""Tests for request body parsing."""

from __future__ import annotations

import pytest

from exchangectl.errors import RequestError
from exchangectl.request import parse_exchange_request


def test_scope_accepts_space_delimited_string():
    request = parse_exchange_request(
        {
            "subject_token": "abc",
            "requested_scope": "build:read deploy:write",
            "audience": "https://build.internal",
        }
    )
    assert request.requested_scope == ("build:read", "deploy:write")
    assert request.audience == ("https://build.internal",)
    assert request.requested_ttl == 3600


def test_scope_accepts_array_and_deduplicates():
    request = parse_exchange_request(
        {
            "subject_token": "abc",
            "requested_scope": ["build:read", "build:read", "deploy:write"],
            "audience": ["https://build.internal", "https://build.internal"],
        }
    )
    assert request.requested_scope == ("build:read", "deploy:write")
    assert request.audience == ("https://build.internal",)


def test_missing_subject_token_is_rejected():
    with pytest.raises(RequestError):
        parse_exchange_request({"subject_token": ""})


def test_non_positive_ttl_is_rejected():
    with pytest.raises(RequestError):
        parse_exchange_request({"subject_token": "abc", "requested_ttl": 0})


def test_actor_token_is_optional():
    request = parse_exchange_request({"subject_token": "abc"})
    assert request.actor_token is None
