"""Unit tests for the policy helpers."""

import datetime
import decimal
import types

import pytest

from pkg.errors import PolicyError
from pkg.policy import is_allowed, policy_target, qualify, resolve_global
from pkg.policy.allowlist import Allowlist, normalize_module, parse_entries


def test_exact_entry_covers_its_target(settings):
    assert is_allowed("decimal.Decimal", settings.entries)
    assert is_allowed("datetime.date", settings.entries)
    assert is_allowed("db.models.User", settings.entries)


def test_namespace_entry_covers_a_direct_member(settings):
    assert is_allowed("db.models.Order", settings.entries)
    assert is_allowed("legacy.cache.Handle", settings.entries)


def test_unlisted_target_is_refused(settings):
    assert not is_allowed("totally.unlisted.Thing", settings.entries)


def test_entries_are_parsed_verbatim():
    texts = ["a.b.C", "a.b.*"]
    assert parse_entries(texts) == texts
    allowlist = Allowlist.from_texts(texts)
    assert allowlist.describe() == texts


def test_entry_must_be_qualified():
    with pytest.raises(PolicyError):
        parse_entries(["Unqualified"])


def test_empty_entry_is_refused():
    with pytest.raises(PolicyError):
        parse_entries(["  "])


def test_non_text_target_is_refused(settings):
    with pytest.raises(PolicyError):
        is_allowed(42, settings.entries)


def test_policy_target_joins_pairs():
    assert policy_target(("datetime", "date")) == "datetime.date"


def test_policy_target_uses_dunder_attributes():
    assert policy_target(decimal.Decimal) == "decimal.Decimal"


def test_policy_target_keeps_strings():
    assert policy_target("db.models.User") == "db.models.User"


def test_legacy_module_alias_is_normalised():
    assert normalize_module("__builtin__") == "builtins"
    assert normalize_module("copy_reg") == "copyreg"
    assert normalize_module("datetime") == "datetime"


def test_qualify_reports_module_and_name():
    assert qualify(decimal.Decimal) == ("decimal", "Decimal")


def test_qualify_rejects_anonymous_objects():
    with pytest.raises(PolicyError):
        qualify(object())


def test_resolve_global_returns_the_member():
    assert resolve_global("datetime", "date") is datetime.date


def test_resolve_global_maps_legacy_module():
    assert resolve_global("__builtin__", "set") is set


def test_resolve_global_refuses_dotted_member():
    with pytest.raises(PolicyError):
        resolve_global("datetime", "date.max")


def test_resolve_global_refuses_missing_module():
    with pytest.raises(PolicyError):
        resolve_global("no_such_module_anywhere", "Thing")


def test_resolve_global_refuses_missing_member():
    with pytest.raises(PolicyError):
        resolve_global("datetime", "no_such_member")


def test_allowlist_entries_property(settings):
    assert settings.allowlist.entries == settings.entries
