"""Tests for severity labels and the shared cleaning helpers."""

from __future__ import annotations

import json

from notchlog import sanitize, schema


def test_severity_alias_is_normalised():
    assert schema.normalize_severity("warn") == "warning"


def test_unknown_severity_falls_back_to_info():
    assert schema.normalize_severity("banana") == "info"


def test_severity_codes():
    assert schema.severity_code("error") == 3
    assert schema.cef_severity("critical") == 9


def test_escape_controls_renders_newline():
    assert sanitize.escape_controls("a\nb") == "a\\nb"


def test_prepare_splits_core_and_extra(login_event):
    core, extra = sanitize.prepare(login_event)

    assert core["actor"] == "alice"
    assert extra == {"src_ip": "10.0.0.5"}


def test_event_type_is_lowercased():
    assert schema.event_type({"event": "AUDIT"}) == "audit"


def test_prepare_does_not_mutate_input(login_event):
    before = json.dumps(login_event, sort_keys=True)
    sanitize.prepare(login_event)
    assert json.dumps(login_event, sort_keys=True) == before
