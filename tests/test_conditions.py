"""Condition evaluation on the baseline operator set."""

from __future__ import annotations

from bucketward.conditions import eval_condition
from bucketward.gateway import RequestContext


def ctx(**kwargs):
    return RequestContext(**kwargs).as_mapping()


def test_empty_condition_is_true():
    assert eval_condition({}, ctx())


def test_string_equals_matches():
    condition = {"StringEquals": {"aws:UserAgent": "pytest/8.0"}}
    assert eval_condition(condition, ctx(headers={"User-Agent": "pytest/8.0"}))


def test_string_equals_mismatch():
    condition = {"StringEquals": {"aws:UserAgent": "pytest/8.0"}}
    assert not eval_condition(condition, ctx(headers={"User-Agent": "curl/8.0"}))


def test_string_like_matches_prefix():
    condition = {"StringLike": {"aws:UserAgent": "pytest*"}}
    assert eval_condition(condition, ctx(headers={"User-Agent": "pytest/8.0"}))


def test_multiple_values_are_or_ed():
    condition = {"StringEquals": {"aws:UserAgent": ["curl/8.0", "pytest/8.0"]}}
    assert eval_condition(condition, ctx(headers={"User-Agent": "pytest/8.0"}))


def test_multiple_keys_are_and_ed():
    condition = {
        "StringEquals": {"aws:UserAgent": "pytest/8.0"},
        "StringLike": {"aws:Referer": "https://console.example/*"},
    }
    matching = ctx(
        headers={
            "User-Agent": "pytest/8.0",
            "Referer": "https://console.example/bucket",
        }
    )
    assert eval_condition(condition, matching)
    mismatch = ctx(
        headers={"User-Agent": "pytest/8.0", "Referer": "https://other.example/x"}
    )
    assert not eval_condition(condition, mismatch)


def test_secure_transport_true():
    condition = {"StringEquals": {"aws:SecureTransport": "true"}}
    assert eval_condition(condition, ctx(tls=True))


def test_missing_key_without_if_exists_is_false():
    condition = {"StringEquals": {"aws:UserAgent": "pytest/8.0"}}
    assert not eval_condition(condition, ctx())


def test_if_exists_passes_when_absent():
    condition = {"StringEqualsIfExists": {"aws:UserAgent": "pytest/8.0"}}
    assert eval_condition(condition, ctx())


def test_if_exists_checks_when_present():
    condition = {"StringEqualsIfExists": {"aws:UserAgent": "pytest/8.0"}}
    assert not eval_condition(condition, ctx(headers={"User-Agent": "curl/8.0"}))
