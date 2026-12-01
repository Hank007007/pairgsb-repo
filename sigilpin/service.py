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
    credential_id = request.get("credential_id", "")
    request_rp_id = request.get("rp_id", "")
    origin = request.get("origin", "")
    tenant_rp_id = tenant_config.get("rp_id", "")

    if not tenant_rp_id:
        return _reject("register", request_rp_id, credential_id, "invalid")
    if not scoping.rp_id_matches(request_rp_id, tenant_rp_id):
        return _reject("register", request_rp_id, credential_id, "rp_mismatch")
    if not scoping.origin_ok(origin, tenant_rp_id):
        return _reject("register", request_rp_id, credential_id, "origin_rejected")

    record = {
        "rp_id": tenant_rp_id,
        "credential_id": credential_id,
        "user_handle": request.get("user_handle"),
        "public_key": request.get("public_key"),
        "sign_count": int(request.get("sign_count", 0) or 0),
        "discoverable": bool(request.get("discoverable", False)),
        "backup_eligible": bool(request.get("backup_eligible", False)),
        "backup_state": bool(request.get("backup_state", False)),
    }

    if not policy.flags_consistent(record):
        return _reject("register", tenant_rp_id, credential_id, "flags_inconsistent")

    if verifier is not None:
        try:
            verified = bool(verifier(record, request))
        except Exception:
            verified = False
        if not verified:
            return _reject(
                "register", tenant_rp_id, credential_id, "signature_invalid"
            )

    try:
        stored = registry.register(record)
    except CredentialError as exc:
        message = str(exc).lower()
        if "tombstone" in message:
            reason = "tombstoned"
        elif "duplicate" in message:
            reason = "duplicate"
        else:
            reason = "invalid"
        return _reject("register", tenant_rp_id, credential_id, reason)

    audit_record = audit.Record(
        action="register",
        rp_id=stored["rp_id"],
        credential_id=stored["credential_id"],
        reason="ok",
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

    credential_id = request.get("credential_id", "")
    request_rp_id = request.get("rp_id", "")
    origin = request.get("origin", "")
    tenant_rp_id = tenant_config.get("rp_id", "")

    if not tenant_rp_id:
        return _reject("authenticate", request_rp_id, credential_id, "rp_mismatch")
    if not scoping.rp_id_matches(request_rp_id, tenant_rp_id):
        return _reject("authenticate", request_rp_id, credential_id, "rp_mismatch")
    if not scoping.origin_ok(origin, request_rp_id):
        return _reject("authenticate", request_rp_id, credential_id, "origin_rejected")

    credential = registry.get(tenant_rp_id, credential_id)
    if credential is None:
        return _reject(
            "authenticate", tenant_rp_id, credential_id, "unknown_credential"
        )

    decision = policy.evaluate(credential, request, tenant_config)
    if not decision["allow"]:
        return _reject(
            "authenticate", tenant_rp_id, credential_id, decision["reason"]
        )

    outcome = counter.check_and_update(
        request.get("counter"), credential["sign_count"]
    )
    if not outcome.ok:
        if outcome.reason == "counter_regression":
            registry.mark_suspended(tenant_rp_id, credential_id)
        return _reject(
            "authenticate", tenant_rp_id, credential_id, outcome.reason
        )

    try:
        verified = bool(verifier(credential, request))
    except Exception:
        verified = False
    if not verified:
        return _reject(
            "authenticate", tenant_rp_id, credential_id, "signature_invalid"
        )

    registry.update_counter(tenant_rp_id, credential_id, outcome.counter)

    audit_record = audit.Record(
        action="authenticate",
        rp_id=tenant_rp_id,
        credential_id=credential_id,
        reason="ok",
    )
    return {
        "ok": True,
        "reason": "ok",
        "rp_id": tenant_rp_id,
        "credential_id": credential_id,
        "counter": outcome.counter,
        "warnings": decision["warnings"],
        "audit": audit_record.as_dict(),
    }
