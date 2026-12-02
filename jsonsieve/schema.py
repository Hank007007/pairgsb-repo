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
from typing import Any, Dict, Iterable, List, Set, Tuple

from .errors import SchemaError
from .normalize import canonical_key
from .parser import ParsedObject

WILDCARD = "*"


def _segments(path: str) -> List[str]:
    return [canonical_key(part) for part in path.split(".")]


def _matches(name: str, allowed: Iterable[str]) -> bool:
    return name in allowed or WILDCARD in allowed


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

    def required_root(self) -> Set[str]:
        return {
            _segments(path)[0]
            for path in self.required
            if len(_segments(path)) == 1
        }

    def subtree(self, segment: str) -> Dict[str, Any]:
        return self.tree.get(segment, {})


def validate(pairs: List[Tuple[str, Any]], schema: TenantSchema) -> None:
    """Raise :class:`SchemaError` if ``pairs`` does not match ``schema``."""

    allowed = schema.root_keys()
    present: Set[str] = set()
    for key, _ in pairs:
        name = canonical_key(key)
        if not _matches(name, allowed):
            raise SchemaError(f"key {name!r} is not whitelisted", path=_pointer(name))
        present.add(name)

    for name in schema.required_root():
        if name not in present:
            raise SchemaError(f"required key {name!r} is missing", path=_pointer(name))

    for _, value in pairs:
        _walk(value, allowed, schema)


def _walk(value: Any, allowed: Set[str], schema: TenantSchema) -> None:
    """Descend through containers, applying the object's whitelist."""

    if isinstance(value, ParsedObject):
        for key, child in value.pairs:
            name = canonical_key(key)
            if name not in allowed and WILDCARD not in allowed:
                continue
            _walk(child, allowed, schema)
    elif isinstance(value, list):
        for item in value:
            _walk(item, allowed, schema)


def _pointer(name: str) -> str:
    return "/" + name.replace("~", "~0").replace("/", "~1")
