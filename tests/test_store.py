"""Cache and channel tests for repeated, identical renders."""

from __future__ import annotations

import pytest

from fmtward import store
from fmtward.channels import email


@pytest.fixture(autouse=True)
def clean_cache():
    store.clear()
    yield
    store.clear()


def test_repeated_render_is_cached():
    context = {"user": {"name": "Ada"}}
    first = store.render_message("t1", "Hi {user.name}", context)
    second = store.render_message("t1", "Hi {user.name}", context)
    assert first == "Hi Ada"
    assert second == first
    assert len(store._CACHE) == 1


def test_distinct_templates_get_distinct_keys():
    store.render_message("t1", "One {user.name}", {"user": {"name": "A"}})
    store.render_message("t1", "Two {user.name}", {"user": {"name": "A"}})
    assert len(store._CACHE) == 2


def test_clear_empties_cache():
    store.render_message("t1", "Hi {user.name}", {"user": {"name": "A"}})
    store.clear()
    assert store._CACHE == {}


def test_email_channel_renders_body():
    context = {"tenant": {"name": "Analytical Engines"}}
    body = email.send("t1", "Welcome to {tenant.name}", context)
    assert body == "Welcome to Analytical Engines"
