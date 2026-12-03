"""Behaviour tests for the JSONL audit sink."""

from __future__ import annotations

import json

from notchlog.sinks import jsonl


def test_login_event_is_one_json_line(tmp_path, login_event):
    path = tmp_path / "audit.jsonl"
    jsonl.emit(login_event, {"path": path})

    lines = path.read_text(encoding="utf-8").splitlines()
    assert len(lines) == 1

    record = json.loads(lines[0])
    assert record["host"] == "web-01"
    assert record["severity"] == "info"
    assert record["msg"] == "login ok"
    assert record["actor"] == "alice"


def test_extra_value_is_present(login_event):
    line = jsonl.format_line(login_event)

    assert "10.0.0.5" in line


def test_append_keeps_events_separate(tmp_path, login_event):
    path = tmp_path / "audit.jsonl"
    jsonl.emit(login_event, {"path": path})
    jsonl.emit(login_event, {"path": path})

    lines = path.read_text(encoding="utf-8").splitlines()
    assert len(lines) == 2
