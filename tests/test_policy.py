"""Policy document parsing."""

from __future__ import annotations

import pytest

from bucketward.policy import flatten_statements, load_policy, raw_statements
from tests.conftest import allow, policy


def test_load_policy_accepts_statement_list():
    document = load_policy([allow()])
    assert document["Version"] == "2012-10-17"
    assert len(document["Statement"]) == 1


def test_load_policy_rejects_scalar():
    with pytest.raises(TypeError):
        load_policy("nope")


def test_raw_statements_keep_original_fields():
    statements = raw_statements(policy(allow(action="s3:*")))
    assert len(statements) == 1
    assert statements[0].effect == "Allow"
    assert statements[0].actions == ("s3:*",)


def test_statement_single_object_is_normalized():
    document = {"Version": "2012-10-17", "Statement": allow()}
    statements = raw_statements(document)
    assert len(statements) == 1


def test_statement_requires_valid_effect():
    document = policy({"Effect": "Maybe", "Action": "s3:GetObject", "Resource": "*"})
    with pytest.raises(ValueError):
        raw_statements(document)


def test_flatten_statements_copies_plain_fields():
    statements = flatten_statements(policy(allow(action="s3:GetObject")))
    assert statements[0].action.values == ("s3:GetObject",)
    assert statements[0].action.negated is False
    assert statements[0].resource.values == ("arn:aws:s3:::reports/*",)
