"""Canonicalisation of parsed documents.

The intake contract fixes the order in which keys, numbers and the reserved
key set are handled; see ``docs/normalize.md`` §3, §4.1 and §9.2. This module
owns the value-level half of that work. Object member order follows the parser
and is preserved here.
"""

from __future__ import annotations

import unicodedata
from typing import Any, Dict, Iterable, List, Tuple

from .errors import PrototypeKeyError
from .parser import JsonNumber, ParsedObject

#: Keys that must never reach a downstream JavaScript consumer.
RESERVED_KEYS = frozenset({"__proto__", "constructor", "prototype"})


def canonical_key(key: str) -> str:
    """Return the canonical (NFKC) form of an object key."""

    return unicodedata.normalize("NFKC", key)


def coerce_number(value: Any) -> Any:
    """Turn a numeric literal into its runtime value.

    Integer literals stay integers; float literals become binary64 floats.
    Values that are already runtime numbers are returned as they are, apart
    from the integral-float and non-finite adjustments applied here.
    """

    if isinstance(value, JsonNumber):
        if value.is_float:
            return float(value.text)
        return int(value.text)
    if isinstance(value, bool):
        return value
    if isinstance(value, float):
        if value != value or value in (float("inf"), float("-inf")):
            return None
        if value.is_integer():
            return int(value)
    return value


class Normalizer:
    """Produces the canonical document from parsed member pairs."""

    def normalize(self, pairs: List[Tuple[str, Any]]) -> Dict[str, Any]:
        return self._normalize_object(pairs)

    # -- internals ------------------------------------------------------

    def _normalize_object(self, pairs: Iterable[Tuple[str, Any]]) -> Dict[str, Any]:
        out: Dict[str, Any] = {}
        for key, value in pairs:
            name = canonical_key(key)
            out[name] = self._normalize_value(value)
        return out

    def _normalize_value(self, value: Any) -> Any:
        if isinstance(value, ParsedObject):
            return self._normalize_object(value.pairs)
        if isinstance(value, list):
            return [self._normalize_value(item) for item in value]
        if isinstance(value, JsonNumber):
            return coerce_number(value)
        return value

    def _apply_key_policy(self, value: Any) -> None:
        """Reject reserved keys anywhere in an already-normalised value."""

        if isinstance(value, dict):
            for key, child in value.items():
                if key in RESERVED_KEYS:
                    raise PrototypeKeyError(
                        f"reserved key {key!r} is not accepted", path=key
                    )
                self._apply_key_policy(child)
        elif isinstance(value, list):
            for item in value:
                self._apply_key_policy(item)
