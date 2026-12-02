"""ARN parsing and fixed-pattern resource matching."""

from __future__ import annotations

import pytest

from bucketward.arn import arn_account, match_action, match_resource, parse_arn


def test_parse_arn_splits_six_fields():
    arn = parse_arn("arn:aws:s3:us-east-1:111122223333:reports/2024/q1.csv")
    assert arn.partition == "aws"
    assert arn.service == "s3"
    assert arn.region == "us-east-1"
    assert arn.account == "111122223333"
    assert arn.resource == "reports/2024/q1.csv"


def test_parse_arn_keeps_colons_in_resource():
    arn = parse_arn("arn:aws:s3:::bucket/key:with:colons")
    assert arn.resource == "bucket/key:with:colons"


def test_parse_arn_rejects_non_arn():
    with pytest.raises(ValueError):
        parse_arn("not-an-arn")


def test_arn_account_reads_account_field():
    assert arn_account("arn:aws:iam::111122223333:root") == "111122223333"
    assert arn_account(None) is None
    assert arn_account("arn:aws:s3:::bucket/key") is None


def test_match_resource_exact():
    assert match_resource(
        "arn:aws:s3:::reports/q1.csv", "arn:aws:s3:::reports/q1.csv"
    )
    assert not match_resource(
        "arn:aws:s3:::reports/q1.csv", "arn:aws:s3:::reports/q2.csv"
    )


def test_match_resource_trailing_wildcard():
    assert match_resource("arn:aws:s3:::reports/*", "arn:aws:s3:::reports/2024/q1.csv")


def test_match_resource_wildcard_in_middle():
    assert match_resource("arn:aws:s3:::reports/*/q1.csv", "arn:aws:s3:::reports/2024/q1.csv")


def test_match_action_exact_and_wildcard():
    assert match_action("s3:GetObject", "s3:GetObject")
    assert match_action("s3:Get*", "s3:GetObject")
