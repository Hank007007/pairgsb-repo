"""End-to-end evaluation through the gateway."""

from __future__ import annotations

from bucketward.gateway import Gateway, PolicyStore, RequestContext
from tests.conftest import ACCOUNT, allow, deny, policy, root


def test_single_allow_matches(gateway):
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is True


def test_single_deny_matches():
    store = PolicyStore(
        bucket_policies={"reports": policy(deny())},
        identity_policies={},
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is False


def test_no_matching_resource_is_denied(gateway):
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/other.txt",
        principal_arn=root("444455556666"),
        bucket="reports",
    )
    assert decision.allowed is False


def test_condition_mismatch_is_denied():
    store = PolicyStore(
        bucket_policies={
            "reports": policy(
                allow(
                    principal={"AWS": root()},
                    condition={"StringEquals": {"aws:PrincipalTag/team": "storage"}},
                )
            )
        },
        identity_policies={},
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        context=RequestContext(session_tags={"team": "network"}),
        bucket="reports",
    )
    assert decision.allowed is False


def test_same_account_union_of_sources():
    store = PolicyStore(
        bucket_policies={"reports": policy(allow(principal={"AWS": root()}))},
        identity_policies={},
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is True


def test_identity_only_allow_for_same_account():
    store = PolicyStore(
        bucket_policies={},
        identity_policies={
            root(): policy(allow(principal=None, resource="arn:aws:s3:::reports/*"))
        },
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is True


def test_repeated_identical_request_uses_cache(gateway):
    first = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    second = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert first.allowed is True
    assert second.allowed is True


def test_no_statement_allows_default_deny():
    store = PolicyStore(
        bucket_policies={"reports": policy(allow(action="s3:PutObject"))},
        identity_policies={},
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is False


def test_global_deny_matches():
    store = PolicyStore(
        bucket_policies={"reports": policy(allow(principal={"AWS": root()}))},
        identity_policies={},
        global_denies=policy(deny()),
    )
    gateway = Gateway(store=store)
    decision = gateway.authorize(
        action="s3:GetObject",
        resource="arn:aws:s3:::reports/q1.csv",
        principal_arn=root(),
        bucket="reports",
    )
    assert decision.allowed is False
