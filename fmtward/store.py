"""Rendered-body cache keyed by template text."""

from __future__ import annotations

import hashlib
from collections.abc import Mapping
from typing import Any

from .render import render

_CACHE: dict[str, str] = {}


def template_key(template: str) -> str:
    """Return the cache key for *template*."""

    digest = hashlib.sha256(template.encode("utf-8")).hexdigest()
    return f"body:{digest}"


def render_message(
    tenant_id: str, template: str, context: Mapping[str, Any]
) -> str:
    """Return the rendered body for *template*, using the cache when possible."""

    key = template_key(template)
    cached = _CACHE.get(key)
    if cached is None:
        cached = render(template, context)
        _CACHE[key] = cached
    return cached


def clear() -> None:
    """Drop every cached body."""

    _CACHE.clear()
