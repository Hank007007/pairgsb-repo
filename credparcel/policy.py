"""Role definitions, scope narrowing, and role TTL ceilings."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import timedelta
from typing import FrozenSet, Iterable

from .errors import LeaseError


@dataclass(frozen=True)
class Role:
    """A permission profile.

    ``scopes`` is the ceiling of what the role may ever cover; ``max_ttl`` is
    the longest lease the role may grant.
    """

    name: str
    scopes: FrozenSet[str]
    max_ttl: timedelta


ROLES = {
    "reader": Role(
        name="reader",
        scopes=frozenset({"read:invoices", "read:reports"}),
        max_ttl=timedelta(hours=1),
    ),
    "editor": Role(
        name="editor",
        scopes=frozenset({"read:invoices", "write:invoices", "read:reports"}),
        max_ttl=timedelta(hours=2),
    ),
    "auditor": Role(
        name="auditor",
        scopes=frozenset({"read:audit", "read:reports"}),
        max_ttl=timedelta(hours=8),
    ),
}


def role_for(name: str) -> Role:
    """Return the role definition for ``name`` or raise ``unknown_role``."""

    try:
        return ROLES[name]
    except KeyError:
        raise LeaseError("unknown_role", f"no such role: {name!r}") from None


def narrow_scopes(role_name: str, requested: Iterable[str]) -> FrozenSet[str]:
    """Intersect ``requested`` scopes with the role's declared scope set."""

    role = role_for(role_name)
    return frozenset(requested) & role.scopes


def max_ttl_for(role_name: str) -> timedelta:
    """Return the role's maximum lease lifetime."""

    return role_for(role_name).max_ttl
