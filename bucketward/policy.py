"""Policy document parsing and statement normalization."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any

from .arn import match_resource


def _as_tuple(value: Any) -> tuple:
    if value is None:
        return ()
    if isinstance(value, (list, tuple)):
        return tuple(value)
    return (value,)


@dataclass(frozen=True)
class Statement:
    """A statement exactly as it appears in the document."""

    sid: str = ""
    effect: str = "Deny"
    actions: tuple = ()
    not_actions: tuple = ()
    resources: tuple = ()
    not_resources: tuple = ()
    principal: Any = None
    not_principal: Any = None
    condition: dict = field(default_factory=dict)


@dataclass(frozen=True)
class Element:
    """A normalized action or resource selector.

    ``negated`` is set for the NotAction / NotResource form: the element then
    covers every value the listed patterns do not cover.
    """

    values: tuple = ()
    negated: bool = False

    def matches(self, value: str) -> bool:
        hit = any(match_resource(pattern, value) for pattern in self.values)
        return not hit if self.negated else hit


@dataclass(frozen=True)
class FlatStatement:
    """A statement with NotAction / NotResource folded into selectors."""

    sid: str = ""
    effect: str = "Deny"
    action: Element = field(default_factory=Element)
    resource: Element = field(default_factory=Element)
    principal: Any = None
    not_principal: Any = None
    condition: dict = field(default_factory=dict)


def _statements(document: Any) -> list:
    if document is None:
        return []
    if isinstance(document, list):
        return list(document)
    if not isinstance(document, dict):
        raise TypeError("policy document must be an object")
    statements = document.get("Statement", [])
    if isinstance(statements, dict):
        return [statements]
    return list(statements)


def load_policy(document: Any) -> dict:
    """Validate and normalize a policy document into a plain mapping."""
    if isinstance(document, list):
        body = {"Version": "2012-10-17", "Statement": document}
    elif isinstance(document, dict):
        body = dict(document)
        body.setdefault("Version", "2012-10-17")
        body.setdefault("Statement", [])
    else:
        raise TypeError("policy document must be an object or a statement list")
    if not isinstance(body["Statement"], (list, dict)):
        raise TypeError("Statement must be an object or a list")
    return body


def _make_statement(raw: dict) -> Statement:
    if not isinstance(raw, dict):
        raise TypeError("statement must be an object")
    effect = raw.get("Effect")
    if effect not in ("Allow", "Deny"):
        raise ValueError("statement Effect must be Allow or Deny")
    return Statement(
        sid=raw.get("Sid", ""),
        effect=effect,
        actions=_as_tuple(raw.get("Action")),
        not_actions=_as_tuple(raw.get("NotAction")),
        resources=_as_tuple(raw.get("Resource")),
        not_resources=_as_tuple(raw.get("NotResource")),
        principal=raw.get("Principal"),
        not_principal=raw.get("NotPrincipal"),
        condition=raw.get("Condition") or {},
    )


def raw_statements(document: Any) -> list:
    """Return statements with their original Action / Resource fields."""
    return [_make_statement(raw) for raw in _statements(load_policy(document))]


def flatten_statements(document: Any) -> list:
    """Return statements with NotAction / NotResource folded into selectors."""
    flattened = []
    for statement in raw_statements(document):
        if statement.not_actions:
            action = Element(statement.not_actions, negated=True)
        else:
            action = Element(statement.actions)
        if statement.not_resources:
            resource = Element(statement.not_resources, negated=True)
        else:
            resource = Element(statement.resources)
        flattened.append(
            FlatStatement(
                sid=statement.sid,
                effect=statement.effect,
                action=action,
                resource=resource,
                principal=statement.principal,
                not_principal=statement.not_principal,
                condition=statement.condition,
            )
        )
    return flattened
