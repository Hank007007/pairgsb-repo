"""Caching of introspection results and the service revocation list.

§7 of the design notes describes the lifetime rules an introspection cache must
obey: a cached result may be reused only while it is still authoritative for
the token it describes.
"""

from __future__ import annotations

import hashlib
import time
from dataclasses import dataclass
from typing import Any, Callable, Dict, Optional


def token_digest(token: str) -> str:
    """Stable cache key for a token string."""
    return hashlib.sha256(token.encode("utf-8")).hexdigest()


@dataclass
class _Entry:
    result: Dict[str, Any]
    expires_at: float


class IntrospectionCache:
    """TTL cache for introspection responses.

    Keys are derived from the token value so the raw credential is not retained
    as a cache key.  Entries are dropped once their TTL elapses.
    """

    def __init__(
        self,
        ttl: float = 60.0,
        clock: Callable[[], float] = time.time,
    ) -> None:
        self._ttl = float(ttl)
        self._clock = clock
        self._entries: Dict[str, _Entry] = {}

    @property
    def ttl(self) -> float:
        return self._ttl

    def get(self, token: str) -> Optional[Dict[str, Any]]:
        entry = self._entries.get(token_digest(token))
        if entry is None:
            return None
        if self._clock() >= entry.expires_at:
            self._entries.pop(token_digest(token), None)
            return None
        return dict(entry.result)

    def put(self, token: str, result: Dict[str, Any]) -> None:
        if not result.get("active"):
            return
        now = self._clock()
        expires_at = now + self._ttl
        # A cached positive is authoritative only while the token is itself
        # within its own exp: lifetime is min(TTL, remaining validity).
        token_exp = result.get("exp")
        if isinstance(token_exp, (int, float)):
            expires_at = min(expires_at, float(token_exp))
        if expires_at <= now:
            self._entries.pop(token_digest(token), None)
            return
        self._entries[token_digest(token)] = _Entry(dict(result), expires_at)

    def invalidate(self, token: str) -> None:
        self._entries.pop(token_digest(token), None)

    def clear(self) -> None:
        self._entries.clear()

    def __len__(self) -> int:
        return len(self._entries)


class RevocationList:
    """Tracks revoked token identifiers (``jti`` claims)."""

    def __init__(self) -> None:
        self._revoked: Dict[str, float] = {}

    def revoke(self, token_id: Optional[str]) -> None:
        if token_id:
            self._revoked[str(token_id)] = time.time()

    def is_revoked(self, token_id: Optional[str]) -> bool:
        return token_id in self._revoked

    def __len__(self) -> int:
        return len(self._revoked)
