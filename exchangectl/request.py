"""Parsing of token exchange request bodies.

The wire format is a JSON object with the fields described in
``docs/exchange-profile.md``.  Scope and audience may be supplied either as
space-delimited strings or as JSON arrays.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping

from .errors import RequestError
from .scope import parse_scope

TOKEN_TYPE_ACCESS = "urn:ietf:params:oauth:token-type:access_token"
DEFAULT_TTL = 3600


@dataclass(frozen=True)
class ExchangeRequest:
    subject_token: str
    subject_token_type: str
    actor_token: str | None
    requested_scope: tuple[str, ...]
    audience: tuple[str, ...]
    requested_ttl: int


def _audience(value: Any) -> tuple[str, ...]:
    if value is None:
        return ()
    if isinstance(value, str):
        value = value.strip()
        return (value,) if value else ()
    if isinstance(value, (list, tuple)):
        items = [item.strip() for item in value if isinstance(item, str) and item.strip()]
        return tuple(dict.fromkeys(items))
    raise RequestError("audience must be a string or an array of strings")


def parse_exchange_request(payload: Mapping[str, Any]) -> ExchangeRequest:
    """Validate ``payload`` and turn it into an :class:`ExchangeRequest`."""
    if not isinstance(payload, Mapping):
        raise RequestError("request body must be an object")

    subject_token = payload.get("subject_token")
    if not isinstance(subject_token, str) or not subject_token.strip():
        raise RequestError("subject_token is required")

    subject_token_type = payload.get("subject_token_type") or TOKEN_TYPE_ACCESS
    if not isinstance(subject_token_type, str):
        raise RequestError("subject_token_type must be a string")

    actor_token = payload.get("actor_token")
    if actor_token is not None:
        if not isinstance(actor_token, str) or not actor_token.strip():
            raise RequestError("actor_token must be a non-empty string")
        actor_token = actor_token.strip()

    requested_scope = parse_scope(payload.get("requested_scope"))
    audience = _audience(payload.get("audience"))

    raw_ttl = payload.get("requested_ttl", DEFAULT_TTL)
    if isinstance(raw_ttl, bool):
        raise RequestError("requested_ttl must be an integer")
    try:
        requested_ttl = int(raw_ttl)
    except (TypeError, ValueError) as exc:
        raise RequestError("requested_ttl must be an integer") from exc
    if requested_ttl <= 0:
        raise RequestError("requested_ttl must be positive")

    return ExchangeRequest(
        subject_token=subject_token,
        subject_token_type=subject_token_type,
        actor_token=actor_token,
        requested_scope=requested_scope,
        audience=audience,
        requested_ttl=requested_ttl,
    )
