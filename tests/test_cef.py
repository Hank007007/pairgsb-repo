"""Behaviour tests for the CEF sink."""

from __future__ import annotations

from notchlog.sinks import cef


def test_header_shape(login_event):
    header = cef.format_header(login_event)

    assert header.startswith("CEF:0|Notch|notchlog|1.0|auth|")
    assert header.endswith("|3|")


def test_extension_has_expected_keys(login_event):
    extension = cef.format_extension(login_event)

    assert "suser=alice" in extension
    assert "app=portal" in extension
    assert "src_ip=10.0.0.5" in extension


def test_login_event_writes_one_line(login_event, collector):
    cef.emit(login_event, {"collector": collector})

    assert len(collector.lines) == 1
    assert collector.lines[0].startswith("CEF:0|")
