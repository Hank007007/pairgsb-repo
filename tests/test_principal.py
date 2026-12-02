"""Principal matching on the baseline AWS key."""

from __future__ import annotations

from bucketward.principal import (
    Caller,
    match_not_principal,
    match_principal,
)


def aws_caller(account="111122223333"):
    return Caller(
        kind="aws",
        arn="arn:aws:iam::{}:root".format(account),
        account=account,
    )


def test_principal_star_matches():
    assert match_principal("*", aws_caller())


def test_principal_account_root_matches():
    principal = {"AWS": "arn:aws:iam::111122223333:root"}
    assert match_principal(principal, aws_caller())


def test_principal_other_account_does_not_match():
    principal = {"AWS": "arn:aws:iam::444455556666:root"}
    assert not match_principal(principal, aws_caller())


def test_principal_aws_star_matches():
    assert match_principal({"AWS": "*"}, aws_caller())


def test_principal_none_does_not_match():
    assert not match_principal(None, aws_caller())


def test_not_principal_excludes_named_aws_principal():
    not_principal = {"AWS": "arn:aws:iam::111122223333:root"}
    assert not match_not_principal(not_principal, aws_caller())


def test_not_principal_admits_unlisted_aws_principal():
    not_principal = {"AWS": "arn:aws:iam::444455556666:root"}
    assert match_not_principal(not_principal, aws_caller())
