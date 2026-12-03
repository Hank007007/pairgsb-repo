"""Selector grammar.

Selectors are opaque ``type:key=value`` strings.  Only the shape is defined
here; what a selector means is a property of the workload attestors that
produce them.
"""

from __future__ import annotations

import re

from .errors import RegistrationError

_SELECTOR_RE = re.compile(
    r"^(?P<type>[a-z0-9][a-z0-9_.-]*):"
    r"(?P<key>[a-z0-9][a-z0-9_.-]*)="
    r"(?P<value>[^\s=]+)$"
)


def parse_selector(selector: object) -> tuple[str, str, str]:
    """Split ``selector`` into ``(type, key, value)``.

    Raises :class:`RegistrationError` with code ``invalid_selector`` when the
    string does not follow the grammar.
    """

    if not isinstance(selector, str):
        raise RegistrationError("selector must be a string", code="invalid_selector")
    match = _SELECTOR_RE.match(selector)
    if match is None:
        raise RegistrationError(
            f"malformed selector: {selector!r}", code="invalid_selector"
        )
    return match.group("type"), match.group("key"), match.group("value")
