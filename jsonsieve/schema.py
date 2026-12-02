"""Tenant whitelist validation.

A tenant schema is a JSON document with three members:

``tenant``
    the tenant identity, a string;
``whitelist``
    a list of dotted paths, each naming one accepted key;
``required``
    an optional list of dotted paths that must be present.

See ``docs/intake-schema.md`` §3 for the meaning of the paths and of the ``*``
segment.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional, Set, Tuple

from .errors import SchemaError
from .normalize import canonical_key
from .parser import ParsedObject

WILDCARD = "*"
_MISSING = object()


def _segments(path: str) -> List[str]:
    return [canonical_key(part) for part in path.split(".")]


@dataclass
class TenantSchema:
    tenant: str
    whitelist: List[str] = field(default_factory=list)
    required: List[str] = field(default_factory=list)

    #: Nested view of the whitelist, keyed by canonical segment.
    tree: Dict[str, Any] = field(default_factory=dict, repr=False)

    def __post_init__(self) -> None:
        self.whitelist = list(self.whitelist)
        self.required = list(self.required)
        self.tree = {}
        for path in self.whitelist:
            node = self.tree
            for segment in _segments(path):
                node = node.setdefault(segment, {})

    @classmethod
    def from_mapping(cls, data: Dict[str, Any]) -> "TenantSchema":
        if not isinstance(data, dict):
            raise ValueError("schema must be a JSON object")
        tenant = data.get("tenant")
        if not isinstance(tenant, str) or not tenant:
            raise ValueError("schema must declare a tenant")
        whitelist = data.get("whitelist", [])
        required = data.get("required", [])
        if not isinstance(whitelist, list) or not all(
            isinstance(item, str) for item in whitelist
        ):
            raise ValueError("whitelist must be a list of strings")
        if not isinstance(required, list) or not all(
            isinstance(item, str) for item in required
        ):
            raise ValueError("required must be a list of strings")
        return cls(tenant=tenant, whitelist=whitelist, required=required)

    @classmethod
    def from_file(cls, path: str) -> "TenantSchema":
        with open(path, "r", encoding="utf-8") as handle:
            return cls.from_mapping(json.load(handle))

    # -- whitelist access ----------------------------------------------

    def root_keys(self) -> Set[str]:
        return set(self.tree.keys())


def validate(document: Any, schema: TenantSchema) -> None:
    """Raise :class:`SchemaError` if ``document`` does not match ``schema``.

    ``document`` may be the parser's member-pair list, a :class:`ParsedObject`,
    or a canonical ``dict``; keys are compared in canonical form either way.
    """

    members = _root_members(document)
    _validate_object(members, schema.tree, ())
    _check_required(members, schema.required)


def _root_members(document: Any) -> List[Tuple[str, Any]]:
    members = _as_members(document)
    if members is None:
        return list(document)
    return members


def _as_members(value: Any) -> Optional[List[Tuple[str, Any]]]:
    if isinstance(value, dict):
        return list(value.items())
    if isinstance(value, ParsedObject):
        return value.pairs
    return None


def _validate_object(
    members: List[Tuple[str, Any]],
    tree: Dict[str, Any],
    segments: Tuple[str, ...],
) -> None:
    """Check one object's members against its whitelist subtree."""

    for key, value in members:
        name = canonical_key(key)
        if name in tree:
            subtree = tree[name]
        elif WILDCARD in tree:
            subtree = tree[WILDCARD]
        else:
            raise SchemaError(
                f"key {name!r} is not whitelisted",
                path=_pointer([*segments, name]),
            )
        child = _as_members(value)
        if child is not None:
            # The whitelist that applies to a nested object is the subtree
            # rooted at the path that led to it. Arrays are not objects:
            # the whitelist does not apply to their elements.
            _validate_object(child, subtree, (*segments, name))


def _check_required(
    members: List[Tuple[str, Any]], required: List[str]
) -> None:
    for path in required:
        segments = _segments(path)
        current = members
        for depth, segment in enumerate(segments):
            value = _MISSING
            for key, candidate in current:
                if canonical_key(key) == segment:
                    value = candidate
                    break
            if value is _MISSING:
                raise SchemaError(
                    f"required key {segment!r} is missing",
                    path=_pointer(segments[: depth + 1]),
                )
            if depth + 1 < len(segments):
                current = _as_members(value)
                if current is None:
                    raise SchemaError(
                        f"required key {segments[depth + 1]!r} is missing",
                        path=_pointer(segments[: depth + 2]),
                    )


def _pointer(segments: List[str]) -> str:
    return "".join(
        "/" + segment.replace("~", "~0").replace("/", "~1") for segment in segments
    )
