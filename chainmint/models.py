"""Data types shared across the exchange service."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional


class ExchangeError(Exception):
    """Raised when an exchange request cannot be honoured.

    ``code`` is a stable, machine-readable identifier; ``status`` mirrors the
    HTTP status the API layer would return.
    """

    def __init__(self, code: str, message: str = "", status: int = 400) -> None:
        super().__init__(message or code)
        self.code = code
        self.message = message or code
        self.status = status

    def __str__(self) -> str:  # pragma: no cover - trivial
        return f"{self.code}: {self.message}"


@dataclass(frozen=True)
class ExchangeConfig:
    """Static service configuration.

    ``allowed_audiences`` is the set of audience patterns this service is
    allowed to mint tokens for.  A pattern may contain ``*`` in the last
    label position of a two-label service name, e.g. ``svc-b.*``.
    """

    issuer: str = "https://chainmint.internal"
    self_audience: str = "chainmint"
    allowed_audiences: List[str] = field(default_factory=lambda: ["svc-b", "svc-b.*", "svc-c"])
    max_chain_depth: int = 3
    default_ttl: int = 300
    cache_ttl: int = 60

    def __post_init__(self) -> None:
        object.__setattr__(self, "allowed_audiences", list(self.allowed_audiences))


@dataclass(frozen=True)
class ExchangeRequest:
    subject_token: str
    requested_audience: str
    requested_scopes: List[str] = field(default_factory=list)
    actor_token: Optional[str] = None

    def __post_init__(self) -> None:
        object.__setattr__(self, "requested_scopes", list(self.requested_scopes))


@dataclass
class ExchangeResponse:
    access_token: str
    issued_token_type: str
    token_type: str
    expires_in: int
    scope: str
    audience: str
    act: Optional[Dict[str, Any]] = None

    def as_dict(self) -> Dict[str, Any]:
        payload: Dict[str, Any] = {
            "access_token": self.access_token,
            "issued_token_type": self.issued_token_type,
            "token_type": self.token_type,
            "expires_in": self.expires_in,
            "scope": self.scope,
            "audience": self.audience,
        }
        if self.act is not None:
            payload["act"] = self.act
        return payload
