"""Behaviour tests for the syslog sink."""

from __future__ import annotations

from notchlog.sinks import syslog


def test_login_event_writes_one_line(login_event, collector):
    syslog.emit(login_event, {"collector": collector})

    assert len(collector.lines) == 1
    line = collector.lines[0]
    assert line.startswith("<110>1 ")
    assert "[notchlog@32473" in line
    assert "web-01" in line
    assert "login ok" in line
    assert "alice" in line


def test_line_carries_actor_and_extra(login_event):
    line = syslog.format_line(login_event)

    assert "alice" in line
    assert "10.0.0.5" in line


def test_timestamp_is_rendered(login_event):
    line = syslog.format_line(login_event)

    assert "2026-01-01T00:00:00" in line
