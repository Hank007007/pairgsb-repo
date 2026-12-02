"""Opaque access tokens: minting, verification and introspection.

Tokens are compact, URL-safe strings with the shape ``<payload>.<sig>`` where
``payload`` is base64url encoded JSON claims and ``sig`` is an HMAC-SHA256 over
the payload using the service signing key.  This is sufficient for an internal
service and avoids third-party dependencies.
"""

from __future__ import annotations

import base64
import hashlib
import hmac
import json
import time
import uuid
from typing import Any, Callable, Dict, Optional


def _b64encode(raw: bytes) -> str:
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode("ascii")


def _b64decode(text: str) -> bytes:
    pad = "=" * (-len(text) % 4)
    return base64.urlsafe_b64decode(text + pad)


class TokenSigner:
    """Signs and verifies token claim payloads."""

    def __init__(self, key: bytes, issuer: str = "https://chainmint.internal") -> None:
        if not isinstance(key, (bytes, bytearray)) or not key:
            raise ValueError("signing key must be non-empty bytes")
        self._key = bytes(key)
        self.issuer = issuer

    def _sign(self, payload: bytes) -> str:
        digest = hmac.new(self._key, payload, hashlib.sha256).digest()
        return _b64encode(digest)

    def mint(self, claims: Dict[str, Any]) -> str:
        """Serialise ``claims`` and return a signed token string."""
        body = dict(claims)
        body.setdefault("iss", self.issuer)
        body.setdefault("jti", uuid.uuid4().hex)
        payload = json.dumps(body, separators=(",", ":"), sort_keys=True).encode("utf-8")
        return f"{_b64encode(payload)}.{self._sign(payload)}"

    def verify(self, token: str) -> Optional[Dict[str, Any]]:
        """Return claims when the signature is valid, otherwise ``None``."""
        if not isinstance(token, str) or token.count(".") != 1:
            return None
        encoded, signature = token.split(".", 1)
        try:
            payload = _b64decode(encoded)
        except (ValueError, TypeError):
            return None
        expected = self._sign(payload)
        if not hmac.compare_digest(expected, signature):
            return None
        try:
            claims = json.loads(payload.decode("utf-8"))
        except (ValueError, UnicodeDecodeError):
            return None
        return claims if isinstance(claims, dict) else None

    def claims(self, token: str) -> Optional[Dict[str, Any]]:
        """Alias for :meth:`verify` for readable call sites."""
        return self.verify(token)


class TokenInspector:
    """RFC 7662 style introspection backed by the local signing key.

    An introspection result is a plain dict with at least ``active``; when the
    token is active the token's own claims are included.  ``active`` is false
    for unknown/forged tokens, tokens past ``exp`` and revoked tokens.
    """

    def __init__(
        self,
        signer: TokenSigner,
        revocations: Optional["RevocationView"] = None,
        clock: Callable[[], float] = time.time,
    ) -> None:
        self._signer = signer
        self._revocations = revocations
        self._clock = clock

    def __call__(self, token: str) -> Dict[str, Any]:
        claims = self._signer.verify(token)
        if claims is None:
            return {"active": False}
        result: Dict[str, Any] = {"active": True}
        result.update(claims)
        if float(claims.get("exp", 0)) <= self._clock():
            result["active"] = False
        if self._revocations is not None and self._revocations.is_revoked(claims.get("jti")):
            result["active"] = False
        return result


class RevocationView:
    """Structural protocol for revocation lookups used by the inspector."""

    def is_revoked(self, token_id: Optional[str]) -> bool:  # pragma: no cover
        raise NotImplementedError
