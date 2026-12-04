"""Public façade for credparcel."""

from __future__ import annotations

from datetime import datetime, timedelta
from typing import Iterable, List, Optional

from . import leases, policy
from .backend import Backend, Credential
from .cache import CredentialCache
from .errors import LeaseError
from .revoke import RevocationRegistry
from .store import LeaseStore


class Service:
    """Issue, renew, revoke, and resolve credential leases.

    All operations take the current instant explicitly; the service never
    reads the system clock.
    """

    def __init__(self) -> None:
        self._store = LeaseStore()
        self._backend = Backend()
        self._cache = CredentialCache()
        self._revocations = RevocationRegistry(self._store)

    # -- issuance ---------------------------------------------------------

    def issue(
        self,
        *,
        subject: str,
        role: str,
        scopes: Iterable[str],
        requested_ttl: timedelta,
        now: datetime,
    ) -> leases.Lease:
        """Issue a new lease and mint its credential."""

        scopes = list(scopes)
        effective = policy.narrow_scopes(role, scopes)
        if not effective:
            raise LeaseError(
                "scope_not_permitted",
                f"none of the requested scopes are covered by role {role!r}",
            )

        lease_id = self._store.next_id()
        version = self._backend.mint(lease_id, effective)
        lease = leases.issue(
            lease_id=lease_id,
            subject=subject,
            role=role,
            requested_scopes=scopes,
            requested_ttl=requested_ttl,
            now=now,
            credential_version=version,
        )
        self._store.put(lease)
        return lease

    # -- renewal ----------------------------------------------------------

    def renew(
        self,
        lease_id: str,
        *,
        requested_ttl: timedelta,
        now: datetime,
        scopes: Optional[Iterable[str]] = None,
    ) -> leases.Lease:
        """Renew an existing lease, optionally carrying a new scope set."""

        lease = self._store.require(lease_id)
        if self._revocations.is_revoked(lease_id):
            raise LeaseError("lease_revoked", f"lease {lease_id!r} is revoked")

        requested = None if scopes is None else frozenset(scopes)
        updated = leases.renew(
            lease,
            now=now,
            requested_ttl=requested_ttl,
            requested_scopes=requested,
            credential_version=lease.credential_version,
        )
        version = self._backend.mint(updated.lease_id, updated.scopes)
        updated = leases.Lease(
            lease_id=updated.lease_id,
            subject=updated.subject,
            role=updated.role,
            scopes=updated.scopes,
            issued_at=updated.issued_at,
            expires_at=updated.expires_at,
            credential_version=version,
        )
        self._store.put(updated)
        return updated

    # -- rotation ---------------------------------------------------------

    def rotate_credential(self, lease_id: str, *, now: datetime) -> str:
        """Ask the backend to re-mint the lease's credential.

        Returns the new credential version. The lease's scopes and expiry are
        unchanged.
        """

        lease = self._store.require(lease_id)
        if self._revocations.is_revoked(lease_id):
            raise LeaseError("lease_revoked", f"lease {lease_id!r} is revoked")
        version = self._backend.mint(lease_id, lease.scopes)
        self._store.put(
            leases.Lease(
                lease_id=lease.lease_id,
                subject=lease.subject,
                role=lease.role,
                scopes=lease.scopes,
                issued_at=lease.issued_at,
                expires_at=lease.expires_at,
                credential_version=version,
            )
        )
        return version

    # -- revocation -------------------------------------------------------

    def revoke_lease(self, lease_id: str, *, now: datetime) -> int:
        count = self._revocations.revoke_lease(lease_id, now=now)
        self._cache.drop(lease_id)
        return count

    def revoke_subject(self, subject: str, *, now: datetime) -> int:
        count = self._revocations.revoke_subject(subject, now=now)
        for lease in self._store.leases_for_subject(subject):
            self._cache.drop(lease.lease_id)
        return count

    def is_revoked(self, lease_id: str) -> bool:
        return self._revocations.is_revoked(lease_id)

    # -- resolution -------------------------------------------------------

    def resolve(self, lease_id: str, *, now: datetime) -> Credential:
        """Return the credential currently attached to ``lease_id``."""

        lease = self._store.require(lease_id)

        # Revocation and expiry are checked on every read path, including the
        # cache path (policy §6.1): a warm entry must never outlive them.
        if self._revocations.is_revoked(lease.lease_id):
            raise LeaseError("lease_revoked", f"lease {lease.lease_id!r} is revoked")
        if lease.is_expired(now):
            raise LeaseError("lease_expired", f"lease {lease.lease_id!r} has expired")

        key = self._cache.key_for(
            lease.lease_id, lease.scopes, lease.credential_version
        )
        cached = self._cache.get(key)
        if cached is not None:
            return cached

        credential = self._backend.fetch(lease.lease_id, lease.credential_version)
        self._cache.put(key, credential)
        return credential

    # -- introspection ----------------------------------------------------

    def get_lease(self, lease_id: str) -> leases.Lease:
        return self._store.require(lease_id)

    def leases_for_subject(self, subject: str) -> List[leases.Lease]:
        return list(self._store.leases_for_subject(subject))

    def cache_stats(self) -> dict:
        return {"hits": self._cache.hits, "misses": self._cache.misses}
