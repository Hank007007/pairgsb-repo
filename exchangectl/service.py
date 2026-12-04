"""Token exchange orchestration."""

from __future__ import annotations

import threading
import time
from dataclasses import dataclass
from typing import Any

from .errors import ReplayDetected, RequestError, TokenRejected
from .issue import ActorToken, SubjectToken, build_claims, sign_claims
from .jwtutil import decode_unverified
from .policy import PolicyStore
from .request import parse_exchange_request
from .scope import downscope
from .store import ReplayStore, default_store
from .verify import verify_token


@dataclass(frozen=True)
class ExchangeResult:
    """Outcome of a successful token exchange."""

    access_token: str
    issued_token_type: str
    token_type: str
    expires_in: int
    scope: tuple[str, ...]
    audience: tuple[str, ...]
    audit: dict


class ExchangeService:
    """Exchanges subject tokens for downscoped access tokens."""

    def __init__(
        self,
        policies: PolicyStore | None = None,
        replay_store: ReplayStore | None = None,
        clock=time.time,
    ) -> None:
        self._policies = policies if policies is not None else PolicyStore()
        self._replays = replay_store if replay_store is not None else default_store()
        self._clock = clock
        self._lock = threading.Lock()
        self._cache: dict[str, ExchangeResult] = {}

    @property
    def policies(self) -> PolicyStore:
        return self._policies

    def exchange(self, client_id: str, payload: dict[str, Any]) -> ExchangeResult:
        """Process one exchange request for ``client_id``."""
        request = parse_exchange_request(payload)
        policy = self._policies.get(client_id)

        now = int(self._clock())

        if not verify_token(request.subject_token, now=now):
            raise TokenRejected("subject token did not pass validation")
        subject = _subject_from_claims(decode_unverified(request.subject_token))

        if subject.issuer not in policy.allowed_subject_issuers:
            raise TokenRejected("subject token issuer is not permitted for this client")

        actor: ActorToken | None = None
        if request.actor_token is not None:
            if not verify_token(request.actor_token, now=now):
                raise TokenRejected("actor token did not pass validation")
            actor = _actor_from_claims(decode_unverified(request.actor_token))
        elif policy.require_actor:
            raise RequestError("an actor token is required for this client")

        narrowed = downscope(
            request.requested_scope,
            subject.scope,
            actor.scope if actor is not None else None,
        )

        cache_key = subject.jti
        with self._lock:
            cached = self._cache.get(cache_key)
        if cached is not None:
            return cached

        if self._replays.seen(subject.jti, subject.exp):
            raise ReplayDetected(
                f"subject token {subject.jti!r} has already been exchanged"
            )

        audience = tuple(request.audience) or tuple(policy.allowed_audiences)

        claims = build_claims(
            subject=subject,
            actor=actor,
            requested_scope=request.requested_scope,
            audience=audience,
            requested_ttl=request.requested_ttl,
            now=now,
        )
        token = sign_claims(claims)

        result = ExchangeResult(
            access_token=token,
            issued_token_type="urn:ietf:params:oauth:token-type:access_token",
            token_type="Bearer",
            expires_in=int(claims["exp"]) - now,
            scope=narrowed,
            audience=audience,
            audit={
                "client_id": client_id,
                "subject": subject.sub,
                "subject_jti": subject.jti,
                "actor": actor.sub if actor is not None else None,
                "requested_scope": list(request.requested_scope),
                "granted_scope": list(narrowed),
                "audience": list(audience),
                "policy_version": self._policies.version,
            },
        )
        with self._lock:
            self._cache[cache_key] = result
        return result


def _subject_from_claims(claims: dict) -> SubjectToken:
    sub = claims.get("sub")
    if not isinstance(sub, str) or not sub:
        raise TokenRejected("subject token has no subject")
    scope = claims.get("scope") or ""
    act = claims.get("act")
    return SubjectToken(
        sub=sub,
        issuer=str(claims.get("iss", "")),
        scope=tuple(scope.split()) if isinstance(scope, str) else tuple(scope),
        exp=int(claims["exp"]),
        jti=str(claims.get("jti", "")),
        act=act if isinstance(act, dict) else None,
    )


def _actor_from_claims(claims: dict) -> ActorToken:
    sub = claims.get("sub")
    if not isinstance(sub, str) or not sub:
        raise TokenRejected("actor token has no subject")
    scope = claims.get("scope") or ""
    act = claims.get("act")
    return ActorToken(
        sub=sub,
        issuer=str(claims.get("iss", "")),
        scope=tuple(scope.split()) if isinstance(scope, str) else tuple(scope),
        exp=int(claims["exp"]),
        jti=str(claims.get("jti", "")),
        act=act if isinstance(act, dict) else None,
    )
