"""Request objects and scope parsing.

A request names a target role, the scope asked for, how long it is wanted, and
why. Scope validity is checked here at creation time.
"""

from __future__ import annotations

import re
import uuid
from dataclasses import dataclass, field

from . import clock

_ACTION = re.compile(r"^[a-z][a-z0-9_]*$")


class ScopeError(ValueError):
    """Raised when a scope string is not well formed."""


def parse_scope(text: str) -> set[str]:
    """Turn a written scope such as ``read+write`` into a set of actions.

    Whitespace around the separator is ignored. Duplicate actions collapse.
    """
    if text is None:
        raise ScopeError("scope is required")
    actions = set()
    for raw in str(text).split("+"):
        action = raw.strip()
        if not action:
            raise ScopeError(f"empty action in scope {text!r}")
        if not _ACTION.match(action):
            raise ScopeError(f"invalid action {action!r} in scope {text!r}")
        actions.add(action)
    return actions


def format_scope(actions) -> str:
    """Render a set of actions back into the canonical written form."""
    return "+".join(sorted(actions))


@dataclass
class Request:
    requester: str
    target_role: str
    scope: set[str]
    duration_seconds: float
    reason: str
    request_id: str = field(default_factory=lambda: uuid.uuid4().hex)
    created_at: str = field(default_factory=clock.utc_iso)
    state: str = "open"
    approvals: list = field(default_factory=list)

    @property
    def approved_scope(self) -> set[str]:
        """Return the intersection of all recorded approval scopes."""
        scopes = [approval.scope for approval in self.approvals]
        if not scopes:
            return set()
        effective = set(scopes[0])
        for scope in scopes[1:]:
            effective &= scope
        return effective


class RequestBook:
    """Creates and stores requests."""

    def __init__(self, directory) -> None:
        self.directory = directory
        self._requests: dict[str, Request] = {}

    def create(self, *, requester, target_role, scope, duration_seconds, reason) -> Request:
        if target_role not in self.directory.roles:
            raise ValueError(f"unknown target role {target_role!r}")
        if not str(reason or "").strip():
            raise ValueError("reason is required")
        if duration_seconds is None or float(duration_seconds) <= 0:
            raise ValueError("duration must be positive")
        actions = parse_scope(scope)
        available = self.directory.role_grants(target_role)
        if not actions <= available:
            unavailable = sorted(actions - available)
            raise ValueError(
                f"target role {target_role!r} cannot grant {unavailable!r}"
            )
        request = Request(
            requester=requester,
            target_role=target_role,
            scope=actions,
            duration_seconds=float(duration_seconds),
            reason=str(reason).strip(),
        )
        self._requests[request.request_id] = request
        return request

    def get(self, request_id: str) -> Request:
        return self._requests[request_id]

    def all(self) -> list[Request]:
        return list(self._requests.values())
