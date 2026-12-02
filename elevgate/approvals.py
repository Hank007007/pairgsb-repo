"""Approval bookkeeping.

An approval records that one person, at one instant, approved a request at a
particular scope. Eligibility and quorum are evaluated from the current
directory and the approvals recorded so far.
"""

from __future__ import annotations

import uuid
from dataclasses import dataclass, field

from . import clock
from .requests import format_scope, parse_scope


@dataclass
class Approval:
    request_id: str
    approver: str
    scope: set[str]
    approval_id: str = field(default_factory=lambda: uuid.uuid4().hex)
    decided_at: str = field(default_factory=clock.utc_iso)


def is_eligible_approver(person: str, request, directory) -> bool:
    """Whether ``person`` may approve ``request`` under the current directory."""
    if person == request.requester:
        return False
    if not directory.is_active(person):
        return False
    if directory.is_delegate_of(person, request.requester):
        return False
    return directory.holds_role(person, request.target_role)


def eligible_approvers(request, directory) -> list[str]:
    """Return the people who may approve ``request``, sorted by name."""
    return sorted(
        person
        for person in directory.people
        if is_eligible_approver(person, request, directory)
    )


def quorum_met(request, directory) -> bool:
    """Whether ``request``'s recorded approvals satisfy its quorum.

    Only distinct, currently eligible approvers count. A high-risk target
    needs two such approvers; every other target needs one.
    """
    needed = 2 if directory.is_high_risk(request.target_role) else 1
    approvers = {
        approval.approver
        for approval in request.approvals
        if is_eligible_approver(approval.approver, request, directory)
    }
    return len(approvers) >= needed


def approval_scope(request, scope=None) -> set[str]:
    """Resolve the scope a single approval carries.

    An approval that does not state a scope approves everything requested.
    """
    if scope is None:
        return set(request.scope)
    if isinstance(scope, str):
        actions = parse_scope(scope)
    else:
        actions = set(scope)
    if not actions <= request.scope:
        wider = sorted(actions - request.scope)
        raise ValueError(
            f"approval scope {wider!r} is wider than request scope"
        )
    return actions


def record_approval(request, approver, directory, *, scope=None) -> Approval:
    """Record an approval for ``request``.

    The approver may state a narrower scope; the recorded scope is resolved
    against the request. Approvals are appended to the request's list.
    """
    if request.state != "open":
        raise ValueError(f"request {request.request_id} is not open")
    resolved = approval_scope(request, scope)
    approval = Approval(
        request_id=request.request_id,
        approver=approver,
        scope=resolved,
    )
    request.approvals.append(approval)
    if quorum_met(request, directory):
        request.state = "approved"
    return approval


def describe_approvals(request) -> list[dict]:
    """Return a JSON-friendly view of the request's approvals."""
    return [
        {
            "approval_id": approval.approval_id,
            "approver": approval.approver,
            "scope": format_scope(approval.scope),
            "decided_at": approval.decided_at,
        }
        for approval in request.approvals
    ]
