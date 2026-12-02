"""Combine policy sources into a decision."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any

from .arn import arn_account, match_action, match_resource
from .conditions import eval_condition
from .policy import raw_statements, Statement
from .principal import Caller, match_not_principal, match_principal


@dataclass(frozen=True)
class Request:
    """An authorization request handed to the evaluator."""

    caller: Caller
    action: str
    resource: str
    context: Any = None
    bucket_account: str | None = None

    @property
    def principal_account(self) -> str | None:
        if self.caller.account:
            return self.caller.account
        if self.caller.arn:
            return arn_account(self.caller.arn)
        return None

    @property
    def resource_account(self) -> str | None:
        if self.bucket_account:
            return self.bucket_account
        return arn_account(self.resource)


@dataclass(frozen=True)
class Decision:
    """The outcome of evaluating a request."""

    allowed: bool
    reason: str = ""
    matched: tuple = field(default_factory=tuple)


def _principal_ok(statement: Statement, caller: Caller) -> bool:
    if caller.anonymous:
        if statement.not_principal is not None:
            return match_not_principal(statement.not_principal, caller)
        return match_principal(statement.principal, caller)
    if statement.not_principal is not None:
        return match_not_principal(statement.not_principal, caller)
    if statement.principal is None:
        return True
    return match_principal(statement.principal, caller)


def _action_ok(statement: Statement, action: str) -> bool:
    if statement.not_actions:
        return not any(match_action(value, action) for value in statement.not_actions)
    if not statement.actions:
        return True
    return any(match_action(value, action) for value in statement.actions)


def _resource_ok(statement: Statement, resource: str) -> bool:
    if statement.not_resources:
        return not any(
            match_resource(value, resource) for value in statement.not_resources
        )
    if not statement.resources:
        return True
    return any(match_resource(value, resource) for value in statement.resources)


def statement_applies(statement: Statement, request: Request) -> bool:
    if not _principal_ok(statement, request.caller):
        return False
    if not _action_ok(statement, request.action):
        return False
    if not _resource_ok(statement, request.resource):
        return False
    if statement.condition and not eval_condition(statement.condition, request.context):
        return False
    return True


def has_allow(statements, request: Request) -> bool:
    return any(
        statement.effect == "Allow" and statement_applies(statement, request)
        for statement in statements
    )


def has_deny(statements, request: Request) -> bool:
    return any(
        statement.effect == "Deny" and statement_applies(statement, request)
        for statement in statements
    )


def evaluate_policy(statements, request: Request) -> Decision:
    """Evaluate one policy source against ``request``."""
    matched = []
    denied = False
    for statement in statements:
        if not statement_applies(statement, request):
            continue
        matched.append(statement.sid or statement.effect)
        if statement.effect == "Deny":
            denied = True
    if denied:
        return Decision(False, "Deny", tuple(matched))
    if matched:
        return Decision(True, "Allow", tuple(matched))
    return Decision(False, "NoMatch", ())


def evaluate(
    bucket_policy: Any,
    identity_policy: Any,
    global_denies: Any,
    request: Request,
) -> Decision:
    """Combine bucket policy, identity policy, and the global deny table."""
    bucket_statements = raw_statements(bucket_policy) if bucket_policy else []
    identity_statements = raw_statements(identity_policy) if identity_policy else []
    global_statements = raw_statements(global_denies) if global_denies else []

    if request.caller.anonymous:
        if has_deny(bucket_statements, request):
            return Decision(False, "ExplicitDeny")
        if has_deny(global_statements, request):
            return Decision(False, "ExplicitDeny")
        if has_allow(bucket_statements, request):
            return Decision(True, "BucketAllow")
        return Decision(False, "AnonymousDeny")

    if (
        has_deny(global_statements, request)
        or has_deny(bucket_statements, request)
        or has_deny(identity_statements, request)
    ):
        return Decision(False, "ExplicitDeny")

    bucket_decision = evaluate_policy(bucket_statements, request)
    identity_decision = evaluate_policy(identity_statements, request)

    same_account = not (
        request.principal_account is not None
        and request.resource_account is not None
        and request.principal_account != request.resource_account
    )
    if same_account:
        allowed = bucket_decision.allowed or identity_decision.allowed
    else:
        allowed = bucket_decision.allowed and identity_decision.allowed

    if allowed:
        return Decision(True, "Allow")
    return Decision(False, "DefaultDeny")
