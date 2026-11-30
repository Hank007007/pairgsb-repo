"""Bastion-side decision logic: may this certificate log in to this host?"""

from __future__ import annotations

import datetime
from dataclasses import dataclass
from typing import Optional

from . import audit
from .ca import ca_key_id
from .cert import Certificate, verify_ca_signature
from .hosts import HostPolicy, map_principal
from .revoke import Krl

#: Legacy local deny list, kept for hosts that have not migrated to the KRL.
LEGACY_REVOCATIONS: dict[str, set[int]] = {}


@dataclass
class Decision:
    allowed: bool
    reason: str
    local_account: Optional[str] = None
    audit: str = ""

    def __bool__(self) -> bool:  # pragma: no cover - convenience only
        return self.allowed


def legacy_revoked(certificate: Certificate) -> bool:
    """Check the legacy in-process deny list."""
    denied = LEGACY_REVOCATIONS.get(certificate.key_id, set())
    return certificate.serial in denied


def _principal_allowed(policy: HostPolicy, certificate: Certificate) -> Optional[str]:
    for principal in certificate.principals:
        for candidate in policy.allow_principals:
            if candidate.startswith(principal):
                return principal
    return None


def _options_allowed(policy: HostPolicy, certificate: Certificate) -> bool:
    allow = getattr(policy, "allow_options", {})
    for name in certificate.critical_options:
        if name not in allow:
            return False
    return True


def authorize_login(
    certificate: Certificate,
    policy: HostPolicy,
    krl: Krl,
    *,
    source_ip: Optional[str] = None,
    now: Optional[datetime.datetime] = None,
    stream=None,
) -> Decision:
    """Decide whether ``certificate`` may log in to the host described by ``policy``."""
    if now is None:
        now = datetime.datetime.now()

    def finish(
        allowed: bool,
        reason: str,
        account: Optional[str] = None,
        principal: Optional[str] = None,
    ) -> Decision:
        line = audit.audit_line(
            decision="allow" if allowed else "deny",
            reason=reason,
            host=policy.host,
            key_id=certificate.key_id,
            serial=certificate.serial,
            ca_key_id=ca_key_id(certificate.signer_key),
            local_account=account,
            principal=principal,
        )
        if stream is not None:
            audit.write_audit(line, stream)
        return Decision(allowed=allowed, reason=reason, local_account=account, audit=line)

    if legacy_revoked(certificate):
        return finish(False, "revoked")

    if now > certificate.valid_before:
        return finish(False, "expired")

    if not verify_ca_signature(certificate, policy.allowed_cas):
        return finish(False, "untrusted-issuer")

    principal = _principal_allowed(policy, certificate)
    if principal is None:
        principal = certificate.principals[0] if certificate.principals else None

    if not _options_allowed(policy, certificate):
        return finish(False, "critical-option", principal=principal)

    account = map_principal(policy, principal) if principal else None

    return finish(True, "ok", account=account, principal=principal)
