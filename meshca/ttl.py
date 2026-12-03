"""The lifetime the signer applies to one SVID.

`policy` turns the inputs that name a lifetime (the entry's override, the
caller's hint) into the single `timedelta` the signer will apply.  The signer
receives that value and does not consult the registry or the request.
"""

from __future__ import annotations

from datetime import timedelta

from .policy import DEFAULT_SVID_TTL, MAX_SVID_TTL


def effective_ttl(
    entry_ttl_seconds: int | None,
    requested_seconds: int | None,
) -> timedelta:
    """Compute the SVID lifetime for one issuance.

    The per-entry override is the grant; a caller may ask for a shorter
    lifetime, and with no override in play the global default applies.
    """

    grant = (
        timedelta(seconds=entry_ttl_seconds)
        if entry_ttl_seconds is not None
        else DEFAULT_SVID_TTL
    )
    ceiling = min(grant, MAX_SVID_TTL)
    if requested_seconds is None:
        return ceiling
    return min(timedelta(seconds=requested_seconds), ceiling)
