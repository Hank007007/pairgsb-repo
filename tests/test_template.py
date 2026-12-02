"""Parsing tests for well-formed templates."""

from __future__ import annotations

import pytest

from fmtward import TemplateSyntaxError, parse


def test_plain_text_is_one_token():
    template = parse("Hello there")
    assert template.tokens == (("text", "Hello there"),)


def test_single_placeholder():
    template = parse("Hi {user.name}")
    assert template.tokens == (("text", "Hi "), ("field", "user.name"))


def test_adjacent_placeholders():
    template = parse("{tenant.name} / {branding.signature}")
    assert template.tokens == (
        ("field", "tenant.name"),
        ("text", " / "),
        ("field", "branding.signature"),
    )


def test_placeholder_padding_is_trimmed():
    template = parse("{ order.number }")
    assert template.tokens == (("field", "order.number"),)


def test_empty_template():
    assert parse("").tokens == ()


@pytest.mark.parametrize(
    "source",
    ["{user.name", "{}", "{   }"],
)
def test_malformed_templates_raise(source):
    with pytest.raises(TemplateSyntaxError):
        parse(source)
