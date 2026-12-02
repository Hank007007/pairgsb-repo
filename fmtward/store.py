"""Rendered-body cache keyed by the exact rendering inputs (spec section 8)."""

from __future__ import annotations

import hashlib
import json
from collections.abc import Mapping
from typing import Any

from .render import render

_CACHE: dict[str, str] = {}


def template_key(template: str) -> str:
    """Return the cache key for *template*."""

    digest = hashlib.sha256(template.encode("utf-8")).hexdigest()
    return f"body:{digest}"


def _context_fingerprint(context: Mapping[str, Any]) -> str:
    """Return a deterministic, content-sensitive representation of *context*."""

    try:
        return json.dumps(
            context,
            sort_keys=True,
            ensure_ascii=False,
            separators=(",", ":"),
            default=str,
        )
    except (TypeError, ValueError):
        return repr(context)


def cache_key(tenant_id: str, template: str, context: Mapping[str, Any]) -> str:
    """Build the cache key from every input that affects the rendered body.

    The key covers the template text, the tenant identity and the context.
    Two renders that differ in any of these inputs never share an entry.
    """

    payload = json.dumps(
        {
            "tenant_id": tenant_id,
            "template": template,
            "context": _context_fingerprint(context),
        },
        sort_keys=True,
        ensure_ascii=False,
        default=str,
    )
    digest = hashlib.sha256(payload.encode("utf-8")).hexdigest()
    return f"body:{digest}"


def render_message(
    tenant_id: str, template: str, context: Mapping[str, Any]
) -> str:
    """Return the rendered body for *template*, using the cache when possible."""

    key = cache_key(tenant_id, template, context)
    cached = _CACHE.get(key)
    if cached is None:
        cached = render(template, context)
        _CACHE[key] = cached
    return cached


def clear() -> None:
    """Drop every cached body."""

    _CACHE.clear()
