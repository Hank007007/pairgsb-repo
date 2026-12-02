"""Scope algebra for RFC 8693 exchanges.

A scope token is a colon separated string.  Two shapes are recognised:

* ``<service>:<action>``            — coarse scope, e.g. ``db:read``
* ``<service>:<action>:<resource>`` — resource scope, e.g. ``db:read:orders``

Scopes are compared after whitespace normalisation and lower-casing by callers
that need case-insensitive matching; the helpers here are exact-string based.
"""

from __future__ import annotations

from typing import Iterable, List, Sequence


def normalize(scope: str) -> str:
    """Strip surrounding whitespace from a single scope token."""
    return scope.strip()


def normalize_many(scopes: Iterable[str]) -> List[str]:
    """Normalise, drop empties, and de-duplicate while preserving order."""
    seen = set()
    out: List[str] = []
    for raw in scopes:
        token = normalize(raw)
        if not token or token in seen:
            continue
        seen.add(token)
        out.append(token)
    return out


def parse(scope: str) -> List[str]:
    """Split a scope token into its colon separated segments."""
    return normalize(scope).split(":")


def merge_scopes(
    requested: Sequence[str],
    granted: Sequence[str],
) -> List[str]:
    """Return the union of ``requested`` and ``granted``.

    Duplicates are removed and order follows the requested-then-granted input.
    """
    return normalize_many([*requested, *granted])


def _resource_match(want: str, have: str) -> bool:
    """Compare two resource-level scopes.

    ``want`` is the scope being requested, ``have`` is a scope the subject
    token already holds.
    """
    want_parts = parse(want)
    have_parts = parse(have)
    if want_parts == have_parts:
        return True
    # A broader grant may cover a narrower request (e.g. ``db:read`` covers
    # ``db:read:orders``); a resource-level grant never covers a different
    # resource and a narrower grant can never cover a broader request.
    return len(have_parts) < len(want_parts) and want_parts[: len(have_parts)] == have_parts


def narrow(granted: Sequence[str], requested: Sequence[str]) -> List[str]:
    """Return ``requested`` filtered to what ``granted`` can cover.

    The result preserves the order of ``requested``.  A requested scope is
    kept when some granted scope covers it.
    """
    available = normalize_many(granted)
    out: List[str] = []
    for token in normalize_many(requested):
        for held in available:
            if _resource_match(token, held):
                out.append(token)
                break
    return out


def intersect_scopes(
    granted: Sequence[str],
    requested: Sequence[str],
) -> List[str]:
    """Return ``requested`` scopes that are covered by ``granted``.

    This is the scope subset operation: a requested scope survives only when
    the subject token actually holds it (exactly, or via a broader grant that
    explicitly covers the requested resource).
    """
    available = normalize_many(granted)
    out: List[str] = []
    for token in normalize_many(requested):
        candidate = normalize(token)
        if candidate in available:
            out.append(candidate)
            continue
        parts = parse(candidate)
        if len(parts) == 2:
            # ``svc:action`` covered by nothing broader at this layer.
            continue
        for held in available:
            held_parts = parse(held)
            if len(held_parts) < len(parts) and parts[: len(held_parts)] == held_parts:
                out.append(candidate)
                break
    return out


def is_subset(
    granted: Sequence[str],
    requested: Sequence[str],
) -> bool:
    """True when every requested scope is covered by ``granted``."""
    wanted = normalize_many(requested)
    return len(intersect_scopes(granted, wanted)) == len(wanted)


def to_scope_string(scopes: Sequence[str]) -> str:
    """Render a scope list as the space separated wire form."""
    return " ".join(normalize_many(scopes))
