"""Claim construction and signing for exchanged access tokens."""

from __future__ import annotations

import time
import uuid
from dataclasses import dataclass

from . import keyring
from .jwtutil import sign
from .scope import format_scope


@dataclass(frozen=True)
class SubjectToken:
    """Identity and limits carried by a validated subject token."""

    sub: str
    issuer: str
    scope: tuple[str, ...]
    exp: int
    jti: str
    act: dict | None = None


@dataclass(frozen=True)
class ActorToken:
    """Identity and delegation context carried by a validated actor token."""

    sub: str
    issuer: str
    scope: tuple[str, ...]
    exp: int
    jti: str
    act: dict | None = None


def build_claims(
    *,
    subject: SubjectToken,
    actor: ActorToken | None,
    requested_scope: tuple[str, ...],
    audience: tuple[str, ...],
    requested_ttl: int,
    now: int | None = None,
) -> dict:
    """Assemble the claims for the exchanged token."""
    if now is None:
        now = int(time.time())

    claims: dict = {
        "iss": keyring.signing_issuer(),
        "sub": subject.sub,
        "aud": list(audience),
        "scope": format_scope(requested_scope),
        "typ": "access_token",
        "iat": now,
        "nbf": now,
        "exp": now + requested_ttl,
        "jti": uuid.uuid4().hex,
    }
    if actor is not None:
        claims["act"] = {"sub": actor.sub}
    return claims


def sign_claims(claims: dict) -> str:
    """Serialise ``claims`` into a signed compact token."""
    kid, secret = keyring.signing_key()
    return sign(claims, secret, kid)
