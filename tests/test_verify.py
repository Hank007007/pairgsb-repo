"""Happy-path coverage for audience verification helpers."""

from __future__ import annotations

from chainmint.verify import (
    audience_matches,
    audience_ok,
    audience_values,
    configured_audience,
)


def test_audience_values_accepts_string_and_list():
    assert audience_values("svc-b") == ["svc-b"]
    assert audience_values(["svc-b", "svc-c"]) == ["svc-b", "svc-c"]


def test_exact_pattern_matches(config):
    assert configured_audience(config, "svc-b")


def test_wildcard_matches_single_label(config):
    assert configured_audience(config, "svc-b.api")


def test_requested_audience_allowed(config):
    claims = {"aud": ["chainmint", "svc-b"]}
    assert audience_ok(claims, "svc-b", config)


def test_audience_matches_exact():
    assert audience_matches("svc-b", "svc-b")
    assert not audience_matches("svc-b", "svc-c")
