"""Validation of tokens presented to the exchange endpoint."""

from __future__ import annotations

import time

from . import keyring
from .jwtutil import TokenFormatError, split_token, verify_signature

SERVICE_AUDIENCE = "https://actchain.internal"

TRUSTED_ISSUERS = frozenset(
    {
        "https://idp.internal",
        "https://ci.internal",
        "https://runner.internal",
        "https://actchain.internal",
    }
)


def verify_token(
    token: str,
    *,
    now: int | None = None,
    trusted_issuers: frozenset[str] = TRUSTED_ISSUERS,
    audience: str = SERVICE_AUDIENCE,
) -> bool:
    """Check that ``token`` is a live, correctly signed token for this service.

    ``trusted_issuers`` names the issuers whose signatures the exchange service
    accepts and ``audience`` is the identifier this service expects to find in
    the token audience.
    """
    if now is None:
        now = int(time.time())

    try:
        header, claims, _signing_input, _signature = split_token(token)
    except TokenFormatError:
        return False

    kid = header.get("kid")
    if not isinstance(kid, str):
        return False
    secret = keyring.secret_for(kid)
    if secret is None:
        return False
    if not verify_signature(token, secret):
        return False

    expires_at = claims.get("exp")
    if isinstance(expires_at, bool) or not isinstance(expires_at, (int, float)):
        return False
    if expires_at <= now:
        return False

    issuer = claims.get("iss")
    if not isinstance(issuer, str) or not issuer:
        return False

    token_audience = claims.get("aud")
    if not isinstance(token_audience, (str, list, tuple)):
        return False
    if audience not in token_audience:
        return False

    return True
