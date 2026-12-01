"""Regression tests for the security-scan findings.

The blobs below are hand-assembled opcode streams so that the dangerous
call paths are exercised directly; the stdlib pickler cannot emit a call
to an unlisted function without executing it first.
"""

import contextlib
import io
import pickle

import pytest

from pkg.errors import PolicyError, RegistryLookupError
from pkg.intake.loader import Settings, load_blob, load_settings
from pkg.policy import is_allowed


def _short_text(text):
    raw = text.encode("utf-8")
    return b"\x8c" + bytes([len(raw)]) + raw


def _stack_global(module, name):
    return _short_text(module) + _short_text(name) + b"\x93"


class _StateBomb:
    """Unlisted class whose ``__setstate__`` records that it ran."""

    setstate_calls = 0

    def __setstate__(self, state):
        type(self).setstate_calls += 1


# -- configuration loading and entry semantics (finding 2) ---------------


def test_settings_entries_match_yaml_spelling():
    entries = load_settings().entries
    assert "db.models.*" in entries
    assert "legacy.cache.*" in entries
    assert "db.models." not in entries
    assert "legacy.cache." not in entries


def test_exact_entry_matches_only_itself(settings):
    assert is_allowed("datetime.date", settings.entries)
    assert not is_allowed("datetime.datetime", settings.entries)


def test_namespace_entry_covers_direct_members_only(settings):
    assert is_allowed("db.models.User", settings.entries)
    assert is_allowed("db.models.Order", settings.entries)
    assert is_allowed("legacy.cache.Handle", settings.entries)
    assert not is_allowed("db.models.sub.Thing", settings.entries)
    assert not is_allowed("db.models_evil.User", settings.entries)
    assert not is_allowed("legacy.cache.foo.Bar", settings.entries)


def test_namespace_semantics_for_custom_entries():
    entries = ("pkg.mod.*", "pkg.exact.Thing")
    assert is_allowed("pkg.mod.Child", entries)
    assert not is_allowed("pkg.mod.sub.Child", entries)
    assert is_allowed("pkg.exact.Thing", entries)
    assert not is_allowed("pkg.exact.Other", entries)


def test_namespace_only_settings_accept_direct_model(models):
    settings = Settings(("db.models.*",), {})
    user = models.User()
    user.name = "ada"
    user.age = 36
    result = load_blob(pickle.dumps(user, protocol=4), settings=settings)
    assert type(result) is models.User
    assert result.name == "ada"
    assert result.age == 36


def test_exact_only_settings_reject_sibling_class():
    settings = Settings(("datetime.date",), {})
    blob = b"\x80\x02cdatetime\ndatetime\n."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


# -- protocol parity and callable guards (findings 1 and 4) --------------


def test_protocol0_print_call_is_refused(settings):
    blob = b"\x80\x00cbuiltins\nprint\n(S'marker'\ntR."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


def test_protocol4_print_call_is_refused_without_execution(settings):
    blob = (
        b"\x80\x04"
        + _stack_global("builtins", "print")
        + b"("
        + _short_text("marker")
        + b"tR."
    )
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        with pytest.raises(PolicyError):
            load_blob(blob, settings=settings)
    assert "marker" not in output.getvalue()


@pytest.mark.parametrize(
    "prefix,use_stack_global",
    [(b"\x80\x00", False), (b"\x80\x02", False), (b"\x80\x04", True), (b"\x80\x05", True)],
)
def test_unlisted_reduce_target_is_refused_at_every_protocol(
    settings, prefix, use_stack_global
):
    if use_stack_global:
        reference = _stack_global("types", "SimpleNamespace")
    else:
        reference = b"ctypes\nSimpleNamespace\n"
    blob = prefix + reference + b")R."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


def test_unlisted_newobj_target_is_refused(settings):
    blob = b"\x80\x04" + _stack_global("types", "SimpleNamespace") + b")\x81."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


def test_deep_namespace_reference_is_refused_on_stack_global_path(settings):
    blob = b"\x80\x04" + _stack_global("db.models.sub", "Thing") + b"."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


def test_memo_then_build_never_runs_setstate_for_unlisted_class(settings):
    _StateBomb.setstate_calls = 0
    blob = (
        b"\x80\x04"
        + _stack_global(_StateBomb.__module__, "_StateBomb.__name__")
        + b")"
        + b"\x81"
        + b"q\x00"
        + b"h\x00"
        + _short_text("state")
        + b"b"
        + b"."
    )
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)
    assert _StateBomb.setstate_calls == 0


# -- persistent references (finding 3) -----------------------------------


def test_unregistered_persistent_id_in_list_is_fatal(settings):
    blob = b"\x80\x04]" + b"K\x01a" + _short_text("ghost-pid") + b"Qa."
    with pytest.raises(RegistryLookupError) as info:
        load_blob(blob, settings=settings)
    assert info.value.pid == "ghost-pid"
    assert "ghost-pid" not in str(info.value)


def test_unregistered_persistent_id_text_opcode_is_fatal(settings):
    with pytest.raises(PolicyError):
        load_blob(b"Pghost-pid\n.", settings=settings)


def test_registered_persistent_ids_still_resolve(settings):
    assert settings.persistent == {"tenant": "default", "shard": "shard-0"}
