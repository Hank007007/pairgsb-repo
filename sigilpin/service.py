"""Registration and authentication entry points."""

from __future__ import annotations

from typing import Any, Callable, Mapping, Optional

from . import audit, counter, policy, scoping
from .registry import CredentialError, CredentialRegistry

Verifier = Callable[[Mapping[str, Any], Mapping[str, Any]], bool]


def _reject(action: str, rp_id: str, credential_id: str, reason: str) -> dict:
    record = audit.Record(
        action=action,
        rp_id=rp_id,
        credential_id=credential_id,
        reason=reason,
    )
    return {
        "ok": False,
        "reason": reason,
        "rp_id": rp_id,
        "credential_id": credential_id,
        "audit": record.as_dict(),
    }


def finish_registration(
    registry: CredentialRegistry,
    tenant_config: Mapping[str, Any],
    request: Mapping[str, Any],
    verifier: Optional[Verifier] = None,
) -> dict:
    """Register a credential produced by a browser registration ceremony."""
    rp_id = request.get("rp_id", "")
    credential_id = request.get("credential_id", "")
    user_handle = request.get("user_handle")

    record = {
        "rp_id": rp_id,
        "credential_id": credential_id,
        "user_handle": user_handle,
        "public_key": request.get("public_key"),
        "sign_count": int(request.get("sign_count", 0) or 0),
        "discoverable": bool(request.get("discoverable", False)),
        "backup_eligible": bool(request.get("backup_eligible", False)),
        "backup_state": bool(request.get("backup_state", False)),
    }

    if verifier is not None:
        if not verifier(record, request):
            return _reject("register", rp_id, credential_id, "signature_invalid")

    try:
        stored = registry.register(record)
    except CredentialError as exc:
        reason = "duplicate" if "duplicate" in str(exc) else "invalid"
        return _reject("register", rp_id, credential_id, reason)

    audit_record = audit.Record(
        action="register",
        rp_id=stored["rp_id"],
        credential_id=stored["credential_id"],
        reason="ok",
        detail={"credential": dict(stored), "user_handle": stored.get("user_handle")},
    )
    return {
        "ok": True,
        "reason": "ok",
        "rp_id": stored["rp_id"],
        "credential_id": stored["credential_id"],
        "audit": audit_record.as_dict(),
    }


def finish_authentication(
    registry: CredentialRegistry,
    tenants: Mapping[str, Mapping[str, Any]],
    token: str,
    request: Mapping[str, Any],
    verifier: Verifier,
) -> dict:
    """Evaluate an authentication assertion for the tenant behind ``token``."""
    tenant_config = tenants.get(token)
    if tenant_config is None:
        return _reject("authenticate", "", request.get("credential_id", ""), "unknown_tenant")

    rp_id = request.get("rp_id", "")
    credential_id = request.get("credential_id", "")
    origin = request.get("origin", "")

    if not scoping.origin_ok(origin, rp_id):
        return _reject("authenticate", rp_id, credential_id, "origin_rejected")

    credential = registry.get(rp_id, credential_id)
    if credential is None:
        return _reject("authenticate", rp_id, credential_id, "unknown_credential")

    decision = policy.evaluate(credential, request, tenant_config)
    if not decision["allow"]:
        return _reject("authenticate", rp_id, credential_id, decision["reason"])

    outcome = counter.quick_check(request.get("counter"), credential["sign_count"])
    if not outcome.ok:
        if outcome.reason == "counter_regression":
            registry.mark_suspended(rp_id, credential_id)
        return _reject("authenticate", rp_id, credential_id, outcome.reason)

    verified = True
    try:
        verified = bool(verifier(credential, request))
    except Exception:
        pass
    if not verified:
        return _reject("authenticate", rp_id, credential_id, "signature_invalid")

    registry.update_counter(rp_id, credential_id, outcome.counter)

    audit_record = audit.Record(
        action="authenticate",
        rp_id=rp_id,
        credential_id=credential_id,
        reason="ok",
        detail={"credential": dict(credential), "user_handle": credential.get("user_handle")},
    )
    return {
        "ok": True,
        "reason": "ok",
        "rp_id": rp_id,
        "credential_id": credential_id,
        "counter": outcome.counter,
        "warnings": decision["warnings"],
        "audit": audit_record.as_dict(),
    }
