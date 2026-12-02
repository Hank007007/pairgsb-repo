"""Token and audience verification helpers.

The helpers here are deliberately small and composable so the exchange flow in
:mod:`chainmint.exchange` reads as a sequence of checks.
"""

from __future__ import annotations

from typing import Any, Dict, List, Optional, Sequence

from .models import ExchangeConfig, ExchangeError


def normalize_audience(value: Optional[str]) -> str:
    """Canonical form of a single audience value."""
    if not isinstance(value, str):
        return ""
    return value.strip()


def audience_values(claim: Any) -> List[str]:
    """Coerce an ``aud`` claim (string or list) into a normalised list."""
    if claim is None:
        return []
    if isinstance(claim, str):
        items: Sequence[Any] = [claim]
    elif isinstance(claim, (list, tuple)):
        items = claim
    else:
        return []
    out: List[str] = []
    for item in items:
        if isinstance(item, str):
            token = normalize_audience(item)
            if token:
                out.append(token)
    return out


def audience_matches(pattern: str, audience: str) -> bool:
    """Return True when ``audience`` satisfies the configured ``pattern``.

    A pattern is either exact or, when it ends in ``.*``, matches any single
    trailing label (``svc-b.*`` covers ``svc-b.api`` but not ``svc-b`` or
    ``svc-b.api.v2``).  Matching is exact and case sensitive; callers are
    responsible for trimming whitespace before calling.
    """
    if not isinstance(pattern, str) or not isinstance(audience, str):
        return False
    if not pattern or not audience:
        return False
    if pattern.endswith(".*"):
        prefix = pattern[:-2]
        if not prefix:
            return False
        remainder = audience[len(prefix) + 1 :] if audience.startswith(prefix + ".") else None
        return remainder is not None and "." not in remainder and remainder != ""
    return pattern == audience


def configured_audience(config: ExchangeConfig, requested: str) -> bool:
    """True when the configuration permits minting for ``requested``."""
    if not isinstance(requested, str) or not requested:
        return False
    normalised = normalize_audience(requested)
    return any(audience_matches(pattern, normalised) for pattern in config.allowed_audiences)


def audience_ok(
    claims: Dict[str, Any],
    requested: str,
    config: ExchangeConfig,
) -> bool:
    """Validate the audience of an exchange request."""
    normalised = normalize_audience(requested)
    if not normalised or not configured_audience(config, normalised):
        return False
    subject_audiences = audience_values(claims.get("aud"))
    # The subject token must name chainmint itself and must itself have been
    # issued for the requested downstream audience (section 4 of the design).
    return (
        normalize_audience(config.self_audience) in subject_audiences
        and normalised in subject_audiences
    )


def ensure_active(
    introspection: Dict[str, Any],
    *,
    now: Optional[float] = None,
) -> None:
    """Reject tokens the authorization server no longer considers active."""
    if not introspection.get("active"):
        raise ExchangeError("invalid_token", "subject token is not active", status=401)


def ensure_scope_present(claims: Dict[str, Any]) -> List[str]:
    """Return the subject token's granted scopes as a list."""
    raw = claims.get("scope")
    if raw is None:
        return []
    if isinstance(raw, str):
        return [part for part in raw.split() if part]
    if isinstance(raw, (list, tuple)):
        return [str(part) for part in raw if str(part).strip()]
    return []


def chain_depth(act: Optional[Dict[str, Any]]) -> int:
    """Number of delegation hops encoded in an ``act`` claim."""
    depth = 0
    node = act
    while isinstance(node, dict):
        depth += 1
        node = node.get("act")
    return depth


def ensure_chain_depth(
    act: Optional[Dict[str, Any]],
    config: ExchangeConfig,
) -> None:
    """Reject a delegation chain that is already at the configured limit."""
    if chain_depth(act) >= config.max_chain_depth:
        raise ExchangeError(
            "chain_too_deep",
            "delegation chain exceeds max_chain_depth",
        )
