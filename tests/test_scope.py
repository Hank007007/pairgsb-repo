"""Unit tests for the scope helpers."""

from __future__ import annotations

from exchangectl.scope import downscope, format_scope, parse_scope


def test_parse_scope_from_string():
    assert parse_scope("a b a") == ("a", "b")


def test_format_scope_round_trip():
    assert parse_scope(format_scope(("a", "b"))) == ("a", "b")


def test_downscope_intersects_request_and_subject():
    assert downscope(["a", "b"], ["b", "c"]) == ("b",)


def test_downscope_includes_actor_scope_when_present():
    assert downscope(["a", "b"], ["a", "b"], ["b"]) == ("b",)
