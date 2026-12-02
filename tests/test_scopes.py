"""Happy-path coverage for scope helpers."""

from __future__ import annotations

from chainmint import scopes


def test_normalize_many_drops_blanks_and_duplicates():
    assert scopes.normalize_many([" a ", "a", "", "b"]) == ["a", "b"]


def test_merge_scopes_unions_inputs():
    merged = scopes.merge_scopes(["db:read"], ["db:read", "db:write"])
    assert merged == ["db:read", "db:write"]


def test_identical_resource_scope_is_covered():
    assert scopes.narrow(["db:read:orders"], ["db:read:orders"]) == ["db:read:orders"]


def test_scope_string_round_trip():
    assert scopes.to_scope_string(["db:read", "db:write"]) == "db:read db:write"


def test_parse_splits_segments():
    assert scopes.parse("db:read:orders") == ["db", "read", "orders"]
