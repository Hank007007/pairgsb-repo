"""Token minting helpers used by the tests."""

from __future__ import annotations

import time
import uuid

from exchangectl import keyring
from exchangectl.jwtutil import sign

CI_KID = "ci-2026"
IDP_KID = "idp-2026"
RUNNER_KID = "runner-2026"


def mint_token(
    *,
    kid: str = CI_KID,
    sub: str = "service-ci",
    issuer: str | None = None,
    audience: str | list[str] = "https://actchain.internal",
    scope: str = "",
    ttl: int = 300,
    typ: str = "access_token",
    act: dict | None = None,
    jti: str | None = None,
    now: int | None = None,
    header_extra: dict | None = None,
) -> str:
    """Mint a signed token for tests."""
    if now is None:
        now = int(time.time())
    secret = keyring.secret_for(kid)
    assert secret is not None, f"unknown kid {kid!r}"
    claims = {
        "iss": issuer if issuer is not None else keyring.issuer_for(kid),
        "sub": sub,
        "aud": audience,
        "scope": scope,
        "typ": typ,
        "iat": now,
        "exp": now + ttl,
        "jti": jti or uuid.uuid4().hex,
    }
    if act is not None:
        claims["act"] = act
    return sign(claims, secret, kid)
