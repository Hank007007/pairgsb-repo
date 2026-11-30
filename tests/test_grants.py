"""Coverage for scope parsing against the client registration."""

from __future__ import annotations

import pytest

from consentloom.grants import ScopeError, parse_scope


def test_parse_scope_accepts_a_subset_of_registration():
    assert parse_scope("openid profile", ["openid", "profile", "email"]) == (
        "openid",
        "profile",
    )


def test_parse_scope_preserves_request_order_and_drops_duplicates():
    assert parse_scope("profile openid profile", ["openid", "profile"]) == (
        "profile",
        "openid",
    )


def test_parse_scope_rejects_anything_outside_registration():
    with pytest.raises(ScopeError):
        parse_scope("openid admin", ["openid", "profile"])


def test_parse_scope_of_empty_request_is_empty():
    assert parse_scope("", ["openid"]) == ()
