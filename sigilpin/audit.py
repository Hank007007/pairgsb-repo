"""Audit records."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Mapping, Optional

_PREFIX_LEN = 8
_MAX_DETAIL_VALUE_LEN = 64
_ALLOWED_DETAIL_KEYS = frozenset(
    {
        "attempt",
        "component",
        "count",
        "note",
        "operation",
        "phase",
        "source",
        "stage",
    }
)


def _sanitise_detail(detail: Optional[Mapping[str, Any]]) -> Optional[dict]:
    """Keep only short, explicitly safe annotations.

    Audit details are written at the record boundary so no call site can leak
    user material (user handles, public keys, signatures, credential bodies).
    """
    if not isinstance(detail, Mapping):
        return None
    cleaned: dict[str, Any] = {}
    for key, value in detail.items():
        name = str(key).lower()
        if name not in _ALLOWED_DETAIL_KEYS:
            continue
        if value is None or isinstance(value, (bool, int, float)):
            cleaned[name] = value
        elif isinstance(value, str) and len(value) <= _MAX_DETAIL_VALUE_LEN:
            cleaned[name] = value
    return cleaned or None


@dataclass
class Record:
    action: str
    rp_id: str
    credential_id: str
    reason: str
    detail: Optional[Mapping[str, Any]] = field(default=None)

    def __post_init__(self) -> None:
        self.credential_id = "" if self.credential_id is None else str(self.credential_id)
        self.credential_id = self.credential_id[:_PREFIX_LEN]
        self.detail = _sanitise_detail(self.detail)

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
