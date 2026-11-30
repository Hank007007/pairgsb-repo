"""Tests for the guard that validates callables before they are invoked."""

import datetime
import decimal
import types

import pytest

from pkg.errors import PolicyError
from pkg.opvm.opcodes import _guard_callable


def test_allowed_class_passes(settings):
    assert _guard_callable(settings.entries, decimal.Decimal) is decimal.Decimal


def test_allowed_function_passes(settings):
    import _codecs

    assert _guard_callable(settings.entries, _codecs.encode) is _codecs.encode


def test_allowed_legacy_class_passes(settings):
    assert _guard_callable(settings.entries, set) is set


def test_unlisted_class_is_refused(settings):
    with pytest.raises(PolicyError):
        _guard_callable(settings.entries, types.SimpleNamespace)


def test_unlisted_function_is_refused(settings):
    with pytest.raises(PolicyError):
        _guard_callable(settings.entries, datetime.datetime.now)


def test_non_callable_is_refused(settings):
    with pytest.raises(PolicyError):
        _guard_callable(settings.entries, 42)


def test_object_without_name_is_refused(settings):
    with pytest.raises(PolicyError):
        _guard_callable(settings.entries, object())


def test_guard_returns_candidate_for_chaining(settings):
    guarded = _guard_callable(settings.entries, decimal.Decimal)
    assert guarded("1.5") == decimal.Decimal("1.5")
