"""Condition operator evaluation."""

from __future__ import annotations

import ipaddress
from typing import Any

from .arn import match_resource

_TRUE = "true"
_FALSE = "false"


def _context_get(context: Any, name: str, default: Any = None) -> Any:
    if context is None:
        return default
    if isinstance(context, dict):
        return context.get(name, default)
    return getattr(context, name, default)


_HEADER_ALIASES = {
    "aws:useragent": "user-agent",
    "aws:referer": "referer",
}


def _headers(context: Any) -> dict:
    headers = _context_get(context, "headers", {}) or {}
    return {str(key).lower(): value for key, value in dict(headers).items()}


def context_values(context: Any, key: str) -> list | None:
    """Return the values a context key carries, or None when absent."""
    lowered = key.lower()
    header_key = _HEADER_ALIASES.get(lowered, lowered)
    if lowered.startswith("aws:principaltag/"):
        tag_key = key.split("/", 1)[1].lower()
        tags = _context_get(context, "session_tags", None) or {}
        values = None
        for raw_key, tag_value in dict(tags).items():
            if str(raw_key).lower() == tag_key:
                values = tag_value
                break
        if values is None:
            return None
        return list(values) if isinstance(values, (list, tuple)) else [values]
    if lowered == "aws:sourceip":
        source_ip = _context_get(context, "source_ip")
        if source_ip is None:
            return None
        return [source_ip]
    if lowered == "aws:securetransport":
        tls = _context_get(context, "tls")
        if tls is None:
            return None
        return [_TRUE if tls else _FALSE]
    values = _headers(context).get(header_key)
    if values is None:
        return None
    return list(values) if isinstance(values, (list, tuple)) else [values]


def _string_equals(actual: list, expected: list) -> bool:
    return any(str(a) == str(e) for a in actual for e in expected)


def _string_like(actual: list, expected: list) -> bool:
    return any(match_resource(str(e), str(a)) for a in actual for e in expected)


def _ip_address(actual: list, expected: list) -> bool:
    networks = []
    for entry in expected:
        try:
            networks.append(ipaddress.ip_network(str(entry), strict=False))
        except ValueError:
            continue
    for value in actual:
        try:
            address = ipaddress.ip_address(str(value))
        except ValueError:
            continue
        if any(address in network for network in networks):
            return True
    return False


def _null(actual: list | None, expected: list) -> bool:
    absent = actual is None
    want_absent = any(str(e).lower() == _TRUE for e in expected)
    return absent if want_absent else not absent


def _for_all_values(func, actual: list, expected: list) -> bool:
    return all(func([value], expected) for value in actual)


def _for_any_value(func, actual: list, expected: list) -> bool:
    return any(func([value], expected) for value in actual)


_BASE_OPERATORS = {
    "stringequals": _string_equals,
    "stringlike": _string_like,
    "arnlike": _string_like,
    "ipaddress": _ip_address,
}


def _evaluate_operator(operator: str, actual: list | None, expected: list) -> bool:
    name = operator
    if_exists = False
    if name.lower().endswith("ifexists"):
        name = name[: -len("ifexists")]
        if_exists = True
    quantifier = None
    if name.lower().startswith("forallvalues:"):
        name = name.split(":", 1)[1]
        quantifier = "all"
    if name.lower().startswith("foranyvalue:"):
        name = name.split(":", 1)[1]
        quantifier = "any"

    if name.lower() == "null":
        return _null(actual, expected)
    if actual is None:
        if quantifier == "all":
            return True
        return True if if_exists else False
    func = _BASE_OPERATORS.get(name.lower())
    if func is None:
        return False
    if quantifier == "all":
        return _for_all_values(func, actual, expected)
    if quantifier == "any":
        return _for_any_value(func, actual, expected)
    return func(actual, expected)


def eval_condition(condition: dict, context: Any) -> bool:
    """Return whether every key in ``condition`` is satisfied by ``context``."""
    if not condition:
        return True
    if not isinstance(condition, dict):
        return False
    for operator, entries in condition.items():
        if not isinstance(entries, dict):
            return False
        for key, expected in entries.items():
            values = expected if isinstance(expected, (list, tuple)) else [expected]
            actual = context_values(context, key)
            if not _evaluate_operator(str(operator), actual, list(values)):
                return False
    return True
