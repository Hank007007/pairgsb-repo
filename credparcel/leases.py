"""Lease issuance and renewal."""

from __future__ import annotations

from dataclasses import dataclass, replace
from datetime import datetime, timedelta
from typing import FrozenSet, Iterable, Optional

from . import policy
from .errors import LeaseError


@dataclass(frozen=True)
class Lease:
    """An immutable grant of scopes to a subject for a bounded time."""

    lease_id: str
    subject: str
    role: str
    scopes: FrozenSet[str]
    issued_at: datetime
    expires_at: datetime
    credential_version: str

    def is_expired(self, now: datetime) -> bool:
        return now >= self.expires_at


def issue(
    *,
    lease_id: str,
    subject: str,
    role: str,
    requested_scopes: Iterable[str],
    requested_ttl: timedelta,
    now: datetime,
    credential_version: str,
) -> Lease:
    """Create a new lease, clamped to the role's scope set and TTL ceiling."""

    definition = policy.role_for(role)
    scopes = policy.narrow_scopes(role, requested_scopes)
    if not scopes:
        raise LeaseError(
            "scope_not_permitted",
            f"none of the requested scopes are covered by role {role!r}",
        )

    ttl = min(requested_ttl, definition.max_ttl)
    return Lease(
        lease_id=lease_id,
        subject=subject,
        role=role,
        scopes=scopes,
        issued_at=now,
        expires_at=now + ttl,
        credential_version=credential_version,
    )


def renew(
    lease: Lease,
    *,
    now: datetime,
    requested_ttl: timedelta,
    requested_scopes: Optional[Iterable[str]] = None,
    credential_version: str,
) -> Lease:
    """Extend a lease and optionally narrow its scope set.

    Renewal is a ratchet: ``expires_at`` never moves backwards and never
    beyond ``issued_at + role.max_ttl`` (§3.4), and scopes may only be
    narrowed (§4.2). Any refusal raises before a new lease is produced, so
    the stored lease is left untouched.
    """

    if lease.is_expired(now):
        raise LeaseError("lease_expired", f"lease {lease.lease_id!r} has expired")

    new_expiry = max(lease.expires_at, now + requested_ttl)

    scopes = lease.scopes
    if requested_scopes is not None:
        requested = frozenset(requested_scopes)
        if not requested <= lease.scopes:
            widening = sorted(requested - lease.scopes)
            raise LeaseError(
                "scope_widening",
                f"renewal of lease {lease.lease_id!r} may not add scopes {widening}",
            )
        scopes = lease.scopes & requested

    ceiling = lease.issued_at + policy.role_for(lease.role).max_ttl
    if new_expiry > ceiling:
        raise LeaseError(
            "ttl_exceeds_ceiling",
            f"renewal of lease {lease.lease_id!r} would expire at {new_expiry}, "
            f"beyond the role ceiling {ceiling}",
        )

    return replace(
        lease,
        scopes=frozenset(scopes),
        expires_at=new_expiry,
        credential_version=credential_version,
    )
