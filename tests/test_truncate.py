"""Truncation behaviour for plain ASCII payloads."""

from __future__ import annotations

from notchlog import sanitize


def test_short_text_is_untouched():
    assert sanitize.truncate_bytes(b"hello", 32) == "hello"


def test_long_text_is_cut_to_limit():
    result = sanitize.truncate_bytes(b"a" * 100, 40)

    assert len(result.encode("utf-8")) <= 40


def test_marker_is_not_added_on_exact_fit():
    assert sanitize.truncate_bytes(b"abcdef", 6) == "abcdef"


def test_clip_text_keeps_prefix():
    assert sanitize.clip_text("abcdefgh", 5) == "ab..."

    assert sanitize.clip_text("abc", 5) == "abc"
