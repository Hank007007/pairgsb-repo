"""Bastion-side decision logic: may this certificate log in to this host?"""

from __future__ import annotations

import datetime
import ipaddress
import re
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
            if _principal_matches(candidate, principal, policy.principal_patterns):
                return principal
    return None


def _principal_matches(candidate: str, principal: str, patterns_enabled: bool) -> bool:
    if not patterns_enabled:
        return candidate == principal
    try:
        return re.fullmatch(candidate, principal) is not None
    except re.error:
        return candidate == principal


def _source_address_ok(
    raw: bytes, allowed_ranges: list[str], source_ip: Optional[str]
) -> bool:
    if source_ip is None:
        return False
    try:
        ip = ipaddress.ip_address(source_ip)
    except ValueError:
        return False
    try:
        cert_networks = [
            ipaddress.ip_network(part.strip(), strict=False)
            for part in raw.decode("utf-8").split(",")
        ]
    except ValueError:
        return False
    if not cert_networks or not any(ip in net for net in cert_networks):
        return False
    if allowed_ranges:
        try:
            allowed_networks = [
                ipaddress.ip_network(item.strip(), strict=False)
                for item in allowed_ranges
            ]
        except ValueError:
            return False
        if not any(ip in net for net in allowed_networks):
            return False
    return True


def _options_allowed(
    policy: HostPolicy, certificate: Certificate, source_ip: Optional[str]
) -> bool:
    allow = policy.allow_options
    for name, raw in certificate.critical_options.items():
        if name not in allow:
            return False
        if name == "force-command":
            if raw.decode("utf-8", "replace") not in allow[name]:
                return False
        elif name == "source-address":
            if not _source_address_ok(raw, allow[name], source_ip):
                return False
        elif name == "verify-required":
            if raw:
                return False
        else:
            if raw.decode("utf-8", "replace") not in allow[name]:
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
        now = datetime.datetime.now(datetime.timezone.utc)
    elif now.tzinfo is None:
        now = now.replace(tzinfo=datetime.timezone.utc)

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

    if krl.is_revoked_for(ca_key_id(certificate.signer_key), certificate.serial):
        return finish(False, "revoked")

    if now < certificate.valid_after:
        return finish(False, "not-yet-valid")

    if now >= certificate.valid_before:
        return finish(False, "expired")

    if not verify_ca_signature(certificate, policy.allowed_cas):
        return finish(False, "untrusted-issuer")

    denied = set(policy.deny_principals)
    if any(principal in denied for principal in certificate.principals):
        return finish(False, "denied-principal")

    principal = _principal_allowed(policy, certificate)
    if principal is None:
        return finish(False, "unknown-principal")

    if not _options_allowed(policy, certificate, source_ip):
        return finish(False, "critical-option", principal=principal)

    account = map_principal(policy, principal)
    if account is None:
        return finish(False, "unmapped-principal", principal=principal)

    return finish(True, "ok", account=account, principal=principal)
