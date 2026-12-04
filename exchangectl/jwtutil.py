"""Compact JWS helpers (HS256) used by the exchange service.

The token format is a compact JWS: ``base64url(header).base64url(claims).base64url(signature)``.
Headers always carry ``alg`` and ``kid``.  Claims are JSON objects.
"""

from __future__ import annotations

import base64
import hashlib
import hmac
import json
from typing import Any


class TokenFormatError(ValueError):
    """Raised when a compact token cannot be parsed."""


def _encode_segment(raw: bytes) -> str:
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode("ascii")


def _decode_segment(segment: str) -> bytes:
    padding = "=" * (-len(segment) % 4)
    return base64.urlsafe_b64decode(segment + padding)


def _canonical_json(value: Any) -> str:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)


def sign(claims: dict, secret: str, kid: str) -> str:
    """Return a compact HS256 JWS for ``claims``."""
    header = {"alg": "HS256", "kid": kid, "typ": "JWT"}
    signing_input = ".".join(
        [
            _encode_segment(_canonical_json(header).encode("utf-8")),
            _encode_segment(_canonical_json(claims).encode("utf-8")),
        ]
    )
    signature = hmac.new(
        secret.encode("utf-8"), signing_input.encode("ascii"), hashlib.sha256
    ).digest()
    return f"{signing_input}.{_encode_segment(signature)}"


def split_token(token: str) -> tuple[dict, dict, str, bytes]:
    """Return ``(header, claims, signing_input, signature)`` for a compact token."""
    if not isinstance(token, str):
        raise TokenFormatError("token must be a string")
    parts = token.split(".")
    if len(parts) != 3:
        raise TokenFormatError("token must have three segments")
    try:
        header = json.loads(_decode_segment(parts[0]).decode("utf-8"))
        claims = json.loads(_decode_segment(parts[1]).decode("utf-8"))
        signature = _decode_segment(parts[2])
    except (ValueError, UnicodeDecodeError) as exc:
        raise TokenFormatError("token is not valid base64url JSON") from exc
    if not isinstance(header, dict) or not isinstance(claims, dict):
        raise TokenFormatError("token segments must be JSON objects")
    signing_input = f"{parts[0]}.{parts[1]}"
    return header, claims, signing_input, signature


def verify_signature(token: str, secret: str) -> bool:
    """Check the HS256 signature of ``token`` using ``secret``."""
    try:
        header, _claims, signing_input, signature = split_token(token)
    except TokenFormatError:
        return False
    if header.get("alg") != "HS256":
        return False
    expected = hmac.new(
        secret.encode("utf-8"), signing_input.encode("ascii"), hashlib.sha256
    ).digest()
    return hmac.compare_digest(expected, signature)


def decode_unverified(token: str) -> dict:
    """Return the claims of ``token`` without checking the signature."""
    return split_token(token)[1]
