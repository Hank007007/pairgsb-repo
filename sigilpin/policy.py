"""Assertion policy: tenant configuration, UV, backup flags, suspension."""

from __future__ import annotations

from typing import Any, Mapping


def _flag(source: Mapping[str, Any], name: str) -> bool:
    return bool(source.get(name, False))


def flags_consistent(credential: Mapping[str, Any]) -> bool:
    """Whether the backup flags on a credential record agree."""
    eligible = _flag(credential, "backup_eligible")
    state = _flag(credential, "backup_state")
    return eligible == state


def evaluate(
    credential: Mapping[str, Any],
    request: Mapping[str, Any],
    tenant_config: Mapping[str, Any],
) -> dict:
    """Evaluate an assertion against a credentialed record.

    Returns a mapping with ``allow``, ``reason`` and ``warnings``.
    """
    reasons: list[str] = []

    if _flag(credential, "suspended"):
        reasons.append("suspended")

    if not flags_consistent(credential):
        reasons.append("flags_inconsistent")

    if _flag(tenant_config, "require_uv") and not _flag(request, "uv"):
        reasons.append("uv_required")

    if reasons:
        return {"allow": False, "reason": reasons[0], "warnings": []}
    return {"allow": True, "reason": "ok", "warnings": []}
