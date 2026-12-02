"""Shared fixtures and helpers for the bucketward test suite."""

from __future__ import annotations

import pytest

from bucketward.gateway import Gateway, PolicyStore, RequestContext


ACCOUNT = "111122223333"
OTHER_ACCOUNT = "444455556666"


def policy(*statements):
    return {"Version": "2012-10-17", "Statement": list(statements)}


def _statement(effect, action, resource, extra):
    statement = {"Effect": effect, "Action": action, "Resource": resource}
    for name, value in extra.items():
        statement[name[:1].upper() + name[1:]] = value
    return statement


def allow(action="s3:GetObject", resource="arn:aws:s3:::reports/*", **extra):
    return _statement("Allow", action, resource, extra)


def deny(action="s3:GetObject", resource="arn:aws:s3:::reports/*", **extra):
    return _statement("Deny", action, resource, extra)


def root(account=ACCOUNT):
    return "arn:aws:iam::{}:root".format(account)


def role_session(account=ACCOUNT, role="Admin", name="alice"):
    return "arn:aws:sts::{}:assumed-role/{}/{}".format(account, role, name)


@pytest.fixture
def context():
    return RequestContext(
        source_ip="10.1.2.3",
        tls=True,
        session_tags={"team": "storage"},
        headers={"User-Agent": "pytest"},
    )


OBJECT = "arn:aws:s3:::reports/q1.csv"


@pytest.fixture
def gateway():
    store = PolicyStore(
        bucket_policies={
            "reports": policy(
                allow(principal={"AWS": root()}, resource=OBJECT)
            )
        },
        identity_policies={root(): policy(allow(principal=None, resource=OBJECT))},
    )
    return Gateway(store=store)
