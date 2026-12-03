"""The lifetime the signer applies to one SVID.

`policy` turns the inputs that name a lifetime (the entry's override, the
caller's hint) into the single `timedelta` the signer will apply.  The signer
receives that value and does not consult the registry or the request.
"""

from __future__ import annotations

from datetime import timedelta

from .errors import IssuanceError
from .policy import DEFAULT_SVID_TTL, MAX_SVID_TTL, MIN_SVID_TTL


def effective_ttl(
    entry_ttl_seconds: int | None,
    requested_seconds: int | None,
) -> timedelta:
    """Compute the SVID lifetime for one issuance.

    The per-entry override is the grant; with no override the global
    default applies.  A caller may ask for a shorter lifetime but can
    never extend past the grant.  The result is clamped to the 24-hour
    ceiling and rejected when it would fall below the one-minute minimum
    (docs/svid-issuance.md 2.1-2.2).
    """

    if entry_ttl_seconds is not None:
        _require_positive_seconds(entry_ttl_seconds, "entry ttl_seconds")
        grant = timedelta(seconds=entry_ttl_seconds)
    else:
        grant = DEFAULT_SVID_TTL
    lifetime = min(grant, MAX_SVID_TTL)
    if requested_seconds is None:
        chosen = lifetime
    else:
        _require_positive_seconds(requested_seconds, "requested ttl_seconds")
        chosen = min(lifetime, timedelta(seconds=requested_seconds))
    if chosen < MIN_SVID_TTL:
        raise IssuanceError(
            f"lifetime {chosen} is below the minimum {MIN_SVID_TTL}",
            code="ttl_out_of_range",
        )
    return chosen


def _require_positive_seconds(value: object, label: str) -> None:
    if not isinstance(value, int) or isinstance(value, bool) or value <= 0:
        raise IssuanceError(
            f"{label} must be a positive integer number of seconds, got {value!r}",
            code="ttl_out_of_range",
        )
