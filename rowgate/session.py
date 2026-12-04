"""Caller sessions: tenant, role and impersonation."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Optional

ROLE_NAMESPACE = "role:"


def qualify_role(role: Optional[str]) -> Optional[str]:
    """Return the namespaced form of ``role``.

    Sessions always carry the namespaced form; callers may pass either.
    """
    if role is None:
        return None
    if ":" in role:
        return role
    return ROLE_NAMESPACE + role


@dataclass
class Session:
    tenant: str
    role: str
    impersonating: Optional[str] = None

    def __post_init__(self):
        self.role = qualify_role(self.role)

    # -- identity ---------------------------------------------------------
    def effective_tenant(self) -> str:
        """The tenant whose rows this session may see."""
        if self.impersonating is not None:
            return self.impersonating
        return self.tenant

    def role_name(self) -> str:
        """The role without its namespace prefix."""
        if ":" in self.role:
            return self.role.split(":", 1)[1]
        return self.role

    def is_impersonating(self) -> bool:
        return self.impersonating is not None

    # -- authorisation ----------------------------------------------------
    def predicate_tenant(self) -> str:
        """The tenant value used when building row predicates."""
        return self.tenant

    def can_bypass(self, roles) -> bool:
        """Whether this session may read across tenants for a table."""
        return self.role in roles

    # -- audit ------------------------------------------------------------
    def audit(self, sql: str, policy_version: int) -> dict:
        return {
            "tenant": self.tenant,
            "role": self.role,
            "impersonating": self.impersonating,
            "effective_tenant": self.effective_tenant(),
            "policy_version": policy_version,
            "sql": sql,
        }
