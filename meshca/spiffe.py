"""Parsing helpers for SPIFFE identifiers.

A SPIFFE ID has the shape ``spiffe://<trust-domain>/<path>``.  The trust
domain is case-insensitive; the path is compared verbatim.
"""

from __future__ import annotations

import re
from dataclasses import dataclass

from .errors import RegistrationError

_SPIFFE_ID_RE = re.compile(
    r"^spiffe://(?P<trust_domain>[A-Za-z0-9._-]+)(?P<path>/[^\s?#]*)?$"
)


@dataclass(frozen=True)
class SpiffeID:
    """A parsed SPIFFE identifier."""

    trust_domain: str
    path: str

    def __str__(self) -> str:
        return f"spiffe://{self.trust_domain}{self.path}"


def parse_spiffe_id(value: object, *, error_code: str = "untrusted_identity") -> SpiffeID:
    """Parse ``value`` into a :class:`SpiffeID`.

    Raises :class:`RegistrationError` when the value is not a syntactically
    valid SPIFFE ID with a non-empty workload path.
    """

    if not isinstance(value, str):
        raise RegistrationError("SPIFFE ID must be a string", code=error_code)
    match = _SPIFFE_ID_RE.match(value)
    if match is None:
        raise RegistrationError(f"malformed SPIFFE ID: {value!r}", code=error_code)
    trust_domain = match.group("trust_domain").lower()
    path = match.group("path") or ""
    if path in ("", "/"):
        raise RegistrationError(
            f"SPIFFE ID must carry a workload path: {value!r}", code=error_code
        )
    return SpiffeID(trust_domain=trust_domain, path=path)


def trust_domain_of(value: object, *, error_code: str = "untrusted_identity") -> str:
    """Return the lower-cased trust domain of a SPIFFE ID."""

    return parse_spiffe_id(value, error_code=error_code).trust_domain
