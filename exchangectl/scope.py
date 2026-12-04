"""Scope helpers.

Scopes are carried as space-delimited strings inside tokens and may arrive as
either strings or arrays on the wire.
"""

from __future__ import annotations

from typing import Any, Iterable


def parse_scope(value: Any) -> tuple[str, ...]:
    """Normalise a scope value into a de-duplicated tuple."""
    if value is None:
        return ()
    if isinstance(value, str):
        parts: Iterable[str] = value.split()
    elif isinstance(value, (list, tuple, set, frozenset)):
        parts = [item for item in value if isinstance(item, str)]
    else:
        return ()
    return tuple(dict.fromkeys(part for part in parts if part))


def format_scope(scopes: Iterable[str]) -> str:
    """Render a scope collection for a token claim."""
    return " ".join(scopes)


def downscope(
    requested: Iterable[str],
    subject_scope: Iterable[str],
    actor_scope: Iterable[str] | None = None,
) -> tuple[str, ...]:
    """Return the scopes permitted by the request and both presented tokens."""
    remaining = set(requested) & set(subject_scope)
    if actor_scope is not None:
        remaining &= set(actor_scope)
    return tuple(sorted(remaining))
