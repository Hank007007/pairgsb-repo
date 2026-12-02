"""Grant issuance, effective scope, revocation, and directory-change hooks."""

from __future__ import annotations

import uuid
from dataclasses import dataclass, field

from . import clock
from .expiry import window as validity_window


@dataclass
class Grant:
    request_id: str
    beneficiary: str
    target_role: str
    scope: set[str]
    start_at: str
    end_at: str
    grant_id: str = field(default_factory=lambda: uuid.uuid4().hex)
    issued_at: str = field(default_factory=clock.utc_iso)
    revoked: bool = False
    revoked_at: str | None = None
    revoked_reason: str | None = None
    approvers: set[str] = field(default_factory=set)


_ROLE_CHANGE_HOOKS: list = []


def on_role_change(callback) -> None:
    """Register a callback fired when the directory reports a role change.

    The callback is called as ``callback(person, roles)``.
    """
    _ROLE_CHANGE_HOOKS.append(callback)


def fire_role_change(person: str, roles) -> None:
    """Notify registered callbacks that ``person`` changed role."""
    for callback in list(_ROLE_CHANGE_HOOKS):
        callback(person, roles)


def effective_scope(request, directory) -> set[str]:
    """Compute the scope a grant issued from ``request`` carries.

    The effective scope is the intersection of what was requested, what the
    approvers approved, and what the target role can grant.
    """
    return (
        set(request.scope)
        & request.approved_scope
        & directory.role_grants(request.target_role)
    )


class GrantBook:
    """Issues grants and answers questions about their lifecycle."""

    def __init__(self, directory, audit=None) -> None:
        self.directory = directory
        self.audit = audit
        self._grants: dict[str, Grant] = {}

    def materialize(self, request, *, start=None) -> Grant:
        """Turn an approved request into a grant."""
        if request.state != "approved":
            raise ValueError(f"request {request.request_id} is not approved")
        if start is None:
            start_at = clock.utc_now()
        else:
            start_at = clock.parse_datetime(start)
        scope = effective_scope(request, self.directory)
        if not scope:
            raise ValueError(f"request {request.request_id} has no effective scope")
        win = validity_window(start_at, request.duration_seconds)
        grant = Grant(
            request_id=request.request_id,
            beneficiary=request.requester,
            target_role=request.target_role,
            scope=scope,
            start_at=start_at.isoformat(),
            end_at=win.end.isoformat(),
            approvers={approval.approver for approval in request.approvals},
        )
        self._grants[grant.grant_id] = grant
        if self.audit is not None:
            self.audit.record(
                "grant.issued",
                actor=request.requester,
                grant_id=grant.grant_id,
                request_id=request.request_id,
                detail={"scope": sorted(grant.scope), "role": grant.target_role},
            )
        return grant

    def get(self, grant_id: str) -> Grant:
        return self._grants[grant_id]

    def find(self, grant_id: str) -> Grant | None:
        return self._grants.get(grant_id)

    def all(self) -> list[Grant]:
        return list(self._grants.values())

    def is_revoked(self, grant_id: str) -> bool:
        grant = self._grants.get(grant_id)
        return grant is None or grant.revoked

    def revoke(
        self,
        grant_id: str,
        *,
        reason: str = "explicit",
        actor: str = "system",
        person: str | None = None,
    ) -> None:
        """Revoke a grant. Revoking twice has no additional effect."""
        grant = self._grants[grant_id]
        if grant.revoked:
            return
        grant.revoked = True
        grant.revoked_at = clock.utc_iso()
        grant.revoked_reason = reason
        if self.audit is not None:
            detail = {
                "reason": reason,
                "person": person if person is not None else grant.beneficiary,
            }
            self.audit.record(
                "grant.revoked",
                actor=actor,
                grant_id=grant_id,
                request_id=grant.request_id,
                detail=detail,
            )

    def revoke_for_person(self, person: str, *, reason: str = "role_change") -> list[str]:
        """React to ``person`` changing role.

        Live grants whose beneficiary or approver is ``person`` are revoked.
        """
        revoked = []
        for grant in list(self._grants.values()):
            if grant.revoked:
                continue
            if grant.beneficiary == person or person in grant.approvers:
                self.revoke(
                    grant.grant_id,
                    reason=reason,
                    actor="system",
                    person=person,
                )
                revoked.append(grant.grant_id)
        return revoked
