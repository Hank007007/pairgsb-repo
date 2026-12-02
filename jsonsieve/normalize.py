"""Canonicalisation of parsed documents.

The intake contract fixes the order in which keys, numbers and the reserved
key set are handled; see ``docs/normalize.md`` §3, §4.1 and §9.2. This module
owns the value-level half of that work. Object member order follows the parser
and is preserved here.
"""

from __future__ import annotations

import math
import unicodedata
from typing import Any, Dict, List, Sequence, Tuple

from .errors import DuplicateKeyError, NumberOutOfRange, PrototypeKeyError
from .parser import JsonNumber, ParsedObject

#: Keys that must never reach a downstream JavaScript consumer.
RESERVED_KEYS = frozenset({"__proto__", "constructor", "prototype"})

#: Inclusive bound for integer acceptance (docs/intake-schema.md section 2.4).
MAX_SAFE_INTEGER = 2**53 - 1


def canonical_key(key: str) -> str:
    """Return the canonical (NFKC) form of an object key."""

    return unicodedata.normalize("NFKC", key)


def pointer(segments: Sequence[str]) -> str:
    """RFC 6901 JSON Pointer for a path of key segments."""

    return "".join(
        "/" + segment.replace("~", "~0").replace("/", "~1") for segment in segments
    )


def coerce_number(value: Any, *, path: str | None = None) -> Any:
    """Turn a numeric literal into its runtime value.

    Integer literals stay integers and must lie within the inclusive range
    ``-MAX_SAFE_INTEGER .. MAX_SAFE_INTEGER``. Float literals become finite
    binary64 floats; a literal that overflows binary64 is rejected, one that
    underflows becomes zero. Negative zero canonicalises to positive zero,
    and a float is never re-typed as an integer, so running this over an
    already coerced value is idempotent.
    """

    if isinstance(value, JsonNumber):
        if value.is_float:
            result = float(value.text)
            if not math.isfinite(result):
                raise NumberOutOfRange(
                    "float literal cannot be represented as binary64", path=path
                )
            return 0.0 if result == 0 else result
        result = int(value.text)
        if abs(result) > MAX_SAFE_INTEGER:
            raise NumberOutOfRange(
                "integer literal is outside the accepted range", path=path
            )
        return result
    if isinstance(value, bool):
        return value
    if isinstance(value, float):
        if not math.isfinite(value):
            raise NumberOutOfRange("non-finite float value", path=path)
        return 0.0 if value == 0 else value
    if isinstance(value, int):
        if abs(value) > MAX_SAFE_INTEGER:
            raise NumberOutOfRange(
                "integer value is outside the accepted range", path=path
            )
        return value
    return value


class Normalizer:
    """Produces the canonical document from parsed member pairs.

    The stages run as whole-document passes in the order fixed by
    ``docs/normalize.md`` section 4.1: canonical keys and duplicate
    detection, then the reserved-key policy, then number coercion.
    """

    def normalize(
        self, pairs: List[Tuple[str, Any]], *, strict: bool = False
    ) -> Dict[str, Any]:
        collapsed = self._canonicalise_object(pairs, strict, ())
        self._reject_reserved_keys(collapsed, ())
        return self._coerce_numbers(collapsed, ())

    # -- stage 2: canonical keys and duplicate detection -----------------

    def _canonicalise_object(
        self,
        pairs: List[Tuple[str, Any]],
        strict: bool,
        segments: Tuple[str, ...],
    ) -> Dict[str, Any]:
        out: Dict[str, Any] = {}
        for key, value in pairs:
            name = canonical_key(key)
            if name in out and strict:
                raise DuplicateKeyError(
                    f"duplicate key {name!r}",
                    path=pointer([*segments, name]),
                )
            # Lenient mode: the last occurrence supplies the value while the
            # first occurrence supplies the position in the canonical output.
            out[name] = self._canonicalise_value(value, strict, (*segments, name))
        return out

    def _canonicalise_value(
        self, value: Any, strict: bool, segments: Tuple[str, ...]
    ) -> Any:
        if isinstance(value, ParsedObject):
            return self._canonicalise_object(value.pairs, strict, segments)
        if isinstance(value, list):
            return [
                self._canonicalise_value(item, strict, (*segments, str(index)))
                for index, item in enumerate(value)
            ]
        return value

    # -- stage 3: reserved keys ------------------------------------------

    def _reject_reserved_keys(self, value: Any, segments: Tuple[str, ...]) -> None:
        if isinstance(value, dict):
            for key, child in value.items():
                if key in RESERVED_KEYS:
                    raise PrototypeKeyError(
                        f"reserved key {key!r} is not accepted",
                        path=pointer([*segments, key]),
                    )
                self._reject_reserved_keys(child, (*segments, key))
        elif isinstance(value, list):
            for index, item in enumerate(value):
                self._reject_reserved_keys(item, (*segments, str(index)))

    # -- stage 4: numbers -------------------------------------------------

    def _coerce_numbers(self, value: Any, segments: Tuple[str, ...]) -> Any:
        if isinstance(value, dict):
            return {
                key: self._coerce_numbers(child, (*segments, key))
                for key, child in value.items()
            }
        if isinstance(value, list):
            return [
                self._coerce_numbers(item, (*segments, str(index)))
                for index, item in enumerate(value)
            ]
        if isinstance(value, JsonNumber):
            return coerce_number(value, path=pointer(segments))
        return value
