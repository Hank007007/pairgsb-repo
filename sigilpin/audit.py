"""Audit records."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Mapping, Optional

_PREFIX_LEN = 8


@dataclass
class Record:
    action: str
    rp_id: str
    credential_id: str
    reason: str
    detail: Optional[Mapping[str, Any]] = field(default=None)

    def as_dict(self) -> dict:
        out = {
            "action": self.action,
            "rp_id": self.rp_id,
            "credential_id": self.credential_id,
            "reason": self.reason,
        }
        if self.detail:
            out["detail"] = dict(self.detail)
        return out

    def render(self) -> str:
        return (
            f"action={self.action} rp_id={self.rp_id} "
            f"credential_id={self.credential_id} reason={self.reason} "
            f"detail={dict(self.detail or {})}"
        )
