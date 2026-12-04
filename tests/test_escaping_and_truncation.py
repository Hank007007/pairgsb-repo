"""Regression tests for log injection and structural truncation."""

from __future__ import annotations

import json

import notchlog
from notchlog import sanitize
from notchlog.sinks import cef, jsonl, syslog


def auth_event(**overrides):
    event = {
        "ts": 1767225600,
        "host": "web-01",
        "app": "portal",
        "severity": "info",
        "event": "auth",
        "msg": "login ok",
        "actor": "alice",
        "extra": {},
    }
    event.update(overrides)
    return event


def test_syslog_structured_data_escapes_values_and_names():
    event = auth_event(
        actor='x]y"z\\w',
        extra={"bad name]": "v=1\\2|3"},
    )
    line = syslog.format_line(event)

    assert 'actor="x\\]y\\"z\\\\w"' in line
    assert "bad_name_" in line
    assert line.count("[notchlog@32473") == 1
    assert line.count("]") >= 2


def test_syslog_msg_newlines_do_not_split_records(collector):
    syslog.emit(auth_event(msg="first\nsecond\rthird"), {"collector": collector})

    assert len(collector.lines) == 1
    assert "\n" not in collector.lines[0]


def test_cef_header_and_extension_escaping(collector):
    event = auth_event(
        event="alert",
        msg="a|b\\c\nd",
        extra={"src_ip": "a=b|c\\d"},
    )
    cef.emit(event, {"collector": collector})

    assert len(collector.lines) == 1
    line = collector.lines[0]
    assert "\n" not in line
    assert "a\\|b\\\\c\\\\nd" in line
    assert "msg=a\\|b\\\\c\\nd" in line
    assert "src_ip=a\\=b\\|c\\\\d" in line


def test_jsonl_extra_cannot_shadow_core_or_add_top_level_keys(tmp_path):
    event = auth_event(
        event="audit",
        severity="info",
        msg="safe",
        extra={"severity": "critical", "msg": "pwned"},
        Extra={"nested": True},
        foo="unknown",
    )
    line = jsonl.format_line(event)
    record = json.loads(line)

    assert record["severity"] == "info"
    assert record["msg"] == "safe"
    assert record["extra"]["severity"] == "critical"
    assert record["extra"]["Extra"] == {"nested": True}
    assert record["extra"]["foo"] == "unknown"
    assert "foo" not in record
    assert "Extra" not in record


def test_debug_is_jsonl_with_extra_object(tmp_path, collector):
    path = tmp_path / "audit.jsonl"
    targets = {
        "syslog": {"collector": collector},
        "jsonl": {"path": path},
        "cef": {"collector": collector},
    }
    notchlog.dispatch(auth_event(event="debug", extra={"src_ip": "10.0.0.5"}), targets)

    record = json.loads(path.read_text(encoding="utf-8").splitlines()[0])
    assert record["event"] == "debug"
    assert record["extra"] == {"src_ip": "10.0.0.5"}


def test_byte_truncation_uses_utf8_boundary_and_marker():
    result = sanitize.truncate_bytes(("中文" * 100).encode("utf-8"), 40)

    assert len(result.encode("utf-8")) <= 40
    assert result.endswith("...")


def test_syslog_truncation_keeps_structured_data_closed():
    event = auth_event(msg="m" * 200, actor="a" * 200)
    line = syslog.format_line(event, limit=80)

    assert len(line.encode("utf-8")) <= 80
    assert "..." in line
    assert line.endswith("]")


def test_jsonl_truncation_is_valid_json_with_marker():
    event = auth_event(event="audit", msg="中文" * 200, extra={"big": "中文" * 200})
    line = jsonl.format_line(event, limit=100)
    record = json.loads(line)

    assert len(line.encode("utf-8")) <= 100
    assert "..." in line
    assert record["event"] == "audit"
    assert record["severity"] == "info"


def test_cef_truncation_never_ends_inside_an_escape():
    event = auth_event(event="alert", msg="x" * 200, extra={"k": "v" * 200})

    for limit in range(40, 200, 10):
        line = cef.format_line(event, limit)
        assert len(line.encode("utf-8")) <= limit
        assert line.endswith("...")

        prefix = line[:-3]
        trailing_slashes = len(prefix) - len(prefix.rstrip("\\"))
        assert trailing_slashes % 2 == 0
