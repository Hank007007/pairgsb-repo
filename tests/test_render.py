"""Rendering tests for ordinary, in-policy templates."""

from __future__ import annotations

import pytest

from fmtward import OutputTooLargeError, parse, render
from fmtward.limits import MAX_OUTPUT_BYTES, check_size


@pytest.fixture()
def context():
    return {
        "user": {
            "name": "Ada Lovelace",
            "email": "ada@example.test",
            "first_name": "Ada",
            "locale": "en-GB",
        },
        "order": {
            "id": "ord_17",
            "number": "A-1001",
            "total": "42.00",
            "currency": "GBP",
        },
        "tenant": {"name": "Analytical Engines", "support_email": "help@example.test"},
        "branding": {"signature": "— The team"},
        "links": {
            "verify_url": "https://example.test/verify/abc",
            "unsubscribe_url": "https://example.test/u/abc",
        },
    }


def test_plain_text_round_trips():
    assert render("No fields here.", {}) == "No fields here."


def test_single_field(context):
    assert render("Hi {user.name}!", context) == "Hi Ada Lovelace!"


def test_multiple_fields(context):
    body = render("{tenant.name}: order {order.number} ({order.total} {order.currency})", context)
    assert body == "Analytical Engines: order A-1001 (42.00 GBP)"


def test_none_renders_empty():
    assert render("[{user.name}]", {"user": {"name": None}}) == "[]"


def test_numbers_use_str(context):
    ctx = {"order": {"number": 1001}}
    assert render("Order {order.number}", ctx) == "Order 1001"


def test_render_accepts_parsed_template(context):
    template = parse("Thanks, {user.first_name}")
    assert render(template, context) == "Thanks, Ada"


def test_small_body_is_within_budget():
    body = render("{branding.signature}", {"branding": {"signature": "bye"}})
    check_size(body)


def test_oversized_text_is_rejected():
    with pytest.raises(OutputTooLargeError):
        check_size("x" * (MAX_OUTPUT_BYTES + 1))
