"""Scope parsing and authorization-code issuance."""

from __future__ import annotations

import secrets
import time
from dataclasses import dataclass
from typing import Iterable

__all__ = [
    "ScopeError",
    "GrantError",
    "AuthorizationCode",
    "parse_scope",
    "issue_code",
    "get_code",
]


class ScopeError(ValueError):
    """The requested scope set is not acceptable for the client."""


class GrantError(ValueError):
    """The authorization code is unknown or no longer usable."""


@dataclass
class AuthorizationCode:
    code: str
    client_id: str
    user_id: str
    redirect_uri: str
    scope: str
    code_challenge: str
    code_challenge_method: str
    issued_at: float
    superseded: bool = False


class CodeStore:
    """In-memory authorization-code storage."""

    def __init__(self) -> None:
        self._codes: dict[str, AuthorizationCode] = {}

    def put(self, entry: AuthorizationCode) -> None:
        self._codes[entry.code] = entry

    def get(self, code: str) -> AuthorizationCode | None:
        return self._codes.get(code)

    def for_principal(self, user_id: str, client_id: str) -> list[AuthorizationCode]:
        return [
            entry
            for entry in self._codes.values()
            if entry.user_id == user_id and entry.client_id == client_id
        ]


#: The store used by this module's helpers.
CODES: CodeStore = CodeStore()


def get_code(code: str) -> AuthorizationCode | None:
    """Return the stored authorization code, if any."""
    return CODES.get(code)


def parse_scope(raw: str | None, registered: Iterable[str]) -> tuple[str, ...]:
    """Parse a space-delimited scope string and validate it against registration.

    The requested scopes must be a subset of the scopes registered for the
    client.  Anything else is rejected outright rather than trimmed.  The
    returned tuple preserves request order and drops duplicates.
    """
    requested = (raw or "").split()
    allowed = set(registered)
    if not set(requested) <= allowed:
        raise ScopeError("requested scope exceeds the client registration")
    return tuple(dict.fromkeys(requested))


def issue_code(
    client_id: str,
    user_id: str,
    redirect_uri: str,
    scope: str,
    code_challenge: str,
    code_challenge_method: str,
) -> AuthorizationCode:
    """Mint a single-use authorization code and record it in the grant store.

    ``scope`` is the granted scope set (already validated against the
    client registration).  A fresh code invalidates any older code still
    outstanding for the same user and client.
    """
    for outstanding in CODES.for_principal(user_id, client_id):
        outstanding.superseded = True
    entry = AuthorizationCode(
        code=secrets.token_urlsafe(32),
        client_id=client_id,
        user_id=user_id,
        redirect_uri=redirect_uri,
        scope=scope,
        code_challenge=code_challenge,
        code_challenge_method=code_challenge_method,
        issued_at=time.time(),
        superseded=False,
    )
    CODES.put(entry)
    return entry
