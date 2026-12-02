"""Field policy tests for paths the whitelist admits."""

from __future__ import annotations

import pytest

from fmtward import InvalidFieldError, validate_path
from fmtward.fields import FIELD_WHITELIST, is_well_formed, lookup


@pytest.mark.parametrize("path", sorted(FIELD_WHITELIST))
def test_whitelisted_paths_validate(path):
    validate_path(path)


@pytest.mark.parametrize(
    "path",
    ["secrets.token", "account.id", "profile.name"],
)
def test_unknown_root_is_rejected(path):
    with pytest.raises(InvalidFieldError):
        validate_path(path)


@pytest.mark.parametrize("path", ["user.name", "order.total", "links.verify_url"])
def test_well_formed_paths(path):
    assert is_well_formed(path)


@pytest.mark.parametrize("path", ["", ".user", "user.", "user..name", "user-name"])
def test_malformed_paths(path):
    assert not is_well_formed(path)


def test_lookup_walks_mappings():
    context = {
        "user": {"name": "Ada"},
        "order": {"number": "A-1001"},
    }
    assert lookup(context, "user.name") == "Ada"
    assert lookup(context, "order.number") == "A-1001"
