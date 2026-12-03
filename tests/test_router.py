"""Routing and end-to-end dispatch tests."""

from __future__ import annotations

import json

import pytest

import notchlog


def targets_for(tmp_path, collector):
    return {
        "syslog": {"collector": collector},
        "jsonl": {"path": tmp_path / "audit.jsonl"},
        "cef": {"collector": collector},
    }


def test_auth_goes_to_syslog(tmp_path, collector, login_event):
    notchlog.dispatch(login_event, targets_for(tmp_path, collector))

    assert len(collector.lines) == 1
    assert collector.lines[0].startswith("<110>1 ")


def test_alert_goes_to_cef(tmp_path, collector, login_event):
    event = dict(login_event, event="alert")
    notchlog.dispatch(event, targets_for(tmp_path, collector))

    assert len(collector.lines) == 1
    assert collector.lines[0].startswith("CEF:0|")


def test_audit_goes_to_jsonl(tmp_path, collector, login_event):
    event = dict(login_event, event="audit")
    notchlog.dispatch(event, targets_for(tmp_path, collector))

    lines = (tmp_path / "audit.jsonl").read_text(encoding="utf-8").splitlines()
    assert len(lines) == 1
    assert json.loads(lines[0])["event"] == "audit"


def test_debug_writes_audit_line(tmp_path, collector, login_event):
    event = dict(login_event, event="debug")
    notchlog.dispatch(event, targets_for(tmp_path, collector))

    lines = (tmp_path / "audit.jsonl").read_text(encoding="utf-8").splitlines()
    assert len(lines) == 1


def test_unknown_event_type_is_rejected(tmp_path, collector, login_event):
    event = dict(login_event, event="mystery")

    with pytest.raises(ValueError):
        notchlog.dispatch(event, targets_for(tmp_path, collector))
