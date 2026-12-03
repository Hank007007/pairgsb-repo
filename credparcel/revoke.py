"""Revocation by lease id and by subject."""

from __future__ import annotations

from datetime import datetime
from typing import Set

from .errors import LeaseError
from .store import LeaseStore


class RevocationRegistry:
    """Tracks which leases have been revoked.

    A revoked lease stays revoked for the life of the process; revocation is
    never undone.
    """

    def __init__(self, store: LeaseStore) -> None:
        self._store = store
        self._revoked: Set[str] = set()

    def is_revoked(self, lease_id: str) -> bool:
        return lease_id in self._revoked

    def revoke_lease(self, lease_id: str, *, now: datetime) -> int:
        """Revoke a single lease by id."""

        self._store.require(lease_id)
        self._revoked.add(lease_id)
        return 1

    def revoke_subject(self, subject: str, *, now: datetime) -> int:
        """Revoke every active lease held by ``subject``."""

        count = 0
        for lease in self._store.all_leases():
            if lease.lease_id == subject and not lease.is_expired(now):
                self._revoked.add(lease.lease_id)
                count += 1
        return count
