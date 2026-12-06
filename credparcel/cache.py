"""In-process credential cache.

The cache is a pure optimisation in front of the backend. A miss costs a
backend round-trip; a hit must be indistinguishable from that round-trip.
"""

from __future__ import annotations

from typing import Dict, FrozenSet, Optional, Tuple

from .backend import Credential


CacheKey = Tuple[str, FrozenSet[str], str]


class CredentialCache:
    """Maps a cache key to a previously fetched credential."""

    def __init__(self) -> None:
        self._entries: Dict[CacheKey, Credential] = {}
        self.hits = 0
        self.misses = 0

    def get(
        self,
        lease_id: str,
        scopes: FrozenSet[str],
        credential_version: str,
    ) -> Optional[Credential]:
        key = self._key_for(lease_id, scopes, credential_version)
        try:
            credential = self._entries[key]
        except KeyError:
            self.misses += 1
            return None
        self.hits += 1
        return credential

    def put(
        self,
        lease_id: str,
        scopes: FrozenSet[str],
        credential_version: str,
        credential: Credential,
    ) -> None:
        key = self._key_for(lease_id, scopes, credential_version)
        self._entries[key] = credential

    def drop(self, lease_id: str) -> None:
        """Forget every entry belonging to ``lease_id``."""

        for key in [k for k in self._entries if k[0] == lease_id]:
            del self._entries[key]

    def clear(self) -> None:
        self._entries.clear()

    @staticmethod
    def _key_for(
        lease_id: str,
        scopes: FrozenSet[str],
        credential_version: str,
    ) -> CacheKey:
        return (lease_id, frozenset(scopes), credential_version)
