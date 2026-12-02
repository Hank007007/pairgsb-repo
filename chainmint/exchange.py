"""The exchange flow: validate a subject token and mint a narrowed token."""

from __future__ import annotations

import time
from typing import Any, Callable, Dict, List, Optional

from . import scopes as scope_ops
from .cache import IntrospectionCache, RevocationList
from .models import (
    ExchangeConfig,
    ExchangeError,
    ExchangeRequest,
    ExchangeResponse,
)
from .tokens import TokenInspector, TokenSigner
from .verify import (
    audience_ok,
    ensure_active,
    ensure_chain_depth,
    ensure_scope_present,
)

ISSUED_TOKEN_TYPE = "urn:ietf:params:oauth:token-type:access_token"
TOKEN_TYPE = "Bearer"


def build_act(
    previous_act: Optional[Dict[str, Any]],
    actor: str,
    *,
    issuer: Optional[str] = None,
) -> Dict[str, Any]:
    """Build the ``act`` claim for a freshly issued token.

    ``previous_act`` is the delegation chain carried by the subject token, if
    any, and ``actor`` identifies the party performing this exchange.
    """
    node: Dict[str, Any] = {"sub": actor}
    if issuer:
        node["iss"] = issuer
    if previous_act is not None:
        # The prior chain is nested beneath the new hop rather than replaced.
        node["act"] = previous_act
    return node


def _actor_identity(claims: Dict[str, Any]) -> str:
    for key in ("client_id", "azp", "sub"):
        value = claims.get(key)
        if isinstance(value, str) and value:
            return value
    return "unknown"


class ExchangeService:
    """Stateful exchange service wiring together verification and minting."""

    def __init__(
        self,
        config: ExchangeConfig,
        signer: TokenSigner,
        inspector: TokenInspector,
        cache: Optional[IntrospectionCache] = None,
        revocations: Optional[RevocationList] = None,
        clock: Callable[[], float] = time.time,
    ) -> None:
        self.config = config
        self.signer = signer
        self.inspector = inspector
        self.cache = cache if cache is not None else IntrospectionCache(config.cache_ttl, clock=clock)
        self.revocations = revocations if revocations is not None else RevocationList()
        self.clock = clock

    def _introspect(self, token: str) -> Dict[str, Any]:
        cached = self.cache.get(token)
        if cached is not None and not self.revocations.is_revoked(cached.get("jti")):
            return cached
        if cached is not None:
            # Revocation state changed: the cached positive is stale.
            self.cache.invalidate(token)
        result = self.inspector(token)
        self.cache.put(token, result)
        return result

    def _subject_claims(self, token: str) -> Dict[str, Any]:
        result = self._introspect(token)
        ensure_active(result)
        return result

    def preview_scopes(self, subject_token: str, requested_scopes: List[str]) -> List[str]:
        """Report which of ``requested_scopes`` the subject token can cover.

        This is a read-only helper used by tooling to show the caller what an
        exchange would grant before the request is submitted.
        """
        claims = self._subject_claims(subject_token)
        return scope_ops.narrow(ensure_scope_present(claims), requested_scopes)

    def handle_exchange(self, request: ExchangeRequest) -> ExchangeResponse:
        """Process one RFC 8693 token exchange request."""
        now = self.clock()
        claims = self._subject_claims(request.subject_token)

        if not audience_ok(claims, request.requested_audience, self.config):
            raise ExchangeError("invalid_audience", "requested audience is not permitted")

        ensure_chain_depth(claims.get("act"), self.config)

        actor = _actor_identity(claims)
        if request.actor_token:
            actor_claims = self._subject_claims(request.actor_token)
            actor = _actor_identity(actor_claims)

        requested = scope_ops.normalize_many(request.requested_scopes)
        granted = ensure_scope_present(claims)
        if requested:
            if not scope_ops.is_subset(granted, requested):
                raise ExchangeError("invalid_scope", "requested scope exceeds the subject token's scope")
            effective = scope_ops.intersect_scopes(granted, requested)
        else:
            effective = scope_ops.normalize_many(granted)

        act = build_act(claims.get("act"), actor, issuer=self.config.issuer)

        subject = claims.get("sub") or actor
        issued_audience = scope_ops.normalize_many(
            [self.config.self_audience, scope_ops.normalize(request.requested_audience)]
        )
        issued_claims: Dict[str, Any] = {
            "sub": subject,
            "aud": issued_audience,
            "scope": scope_ops.to_scope_string(effective),
            "client_id": actor,
            "act": act,
            "exp": now + self.config.default_ttl,
            "iat": now,
        }
        token = self.signer.mint(issued_claims)
        return ExchangeResponse(
            access_token=token,
            issued_token_type=ISSUED_TOKEN_TYPE,
            token_type=TOKEN_TYPE,
            expires_in=self.config.default_ttl,
            scope=issued_claims["scope"],
            audience=scope_ops.normalize(request.requested_audience),
            act=act,
        )


def handle_exchange(service: ExchangeService, request: ExchangeRequest) -> ExchangeResponse:
    """Convenience wrapper around :meth:`ExchangeService.handle_exchange`."""
    return service.handle_exchange(request)
