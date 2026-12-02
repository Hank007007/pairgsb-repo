"""Convenience facade wiring the pieces together for callers and tests."""

from __future__ import annotations

from . import approvals, grants, use
from .approvals import record_approval
from .audit import AuditLog
from .grants import Grant
from .requests import RequestBook
from .roles import Directory


class Elevgate:
    """A small in-memory deployment of the elevation service."""

    def __init__(self) -> None:
        self.directory = Directory()
        self.audit = AuditLog()
        self.requests = RequestBook(self.directory)
        self.grants = grants.GrantBook(self.directory, self.audit)

    # -- request / approval ----------------------------------------------

    def request(self, **kwargs):
        created = self.requests.create(**kwargs)
        self.audit.record(
            "request.created",
            actor=created.requester,
            request_id=created.request_id,
            detail={"role": created.target_role, "scope": sorted(created.scope)},
        )
        return created

    def approve(self, request, approver, *, scope=None):
        approval = record_approval(request, approver, self.directory, scope=scope)
        self.audit.record(
            "approval.recorded",
            actor=approver,
            request_id=request.request_id,
            detail={"scope": sorted(approval.scope)},
        )
        if request.state == "approved":
            self.audit.record(
                "request.approved",
                actor="system",
                request_id=request.request_id,
            )
        return approval

    def eligible(self, request):
        return approvals.eligible_approvers(request, self.directory)

    # -- issuance ---------------------------------------------------------

    def issue(self, request, *, start=None):
        return self.grants.materialize(request, start=start)

    # -- enforcement ------------------------------------------------------

    def use(self, grant_id, action, *, now=None):
        return use.check_use(self.grants, grant_id, action, now=now)

    # -- directory changes ------------------------------------------------

    def role_change(self, person, roles=()):
        revoked = self.grants.revoke_for_person(person, reason="role_change")
        grants.fire_role_change(person, roles)
        return revoked

    def revoke(self, grant_id, *, reason="explicit", actor="system"):
        self.grants.revoke(grant_id, reason=reason, actor=actor)
