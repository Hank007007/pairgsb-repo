"""Append-only structured audit log."""

from __future__ import annotations

import json
import os
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Optional


REASONS = frozenset(
    {
        "login_ok",
        "bad_password",
        "user_not_found",
        "locked",
        "pepper_missing",
        "rehash_done",
        "rehash_failed",
    }
)


@dataclass(frozen=True)
class Record:
    """One audit line.

    ``detail`` is free-form and is only meant for short operator notes; it
    never carries credential material.
    """

    user_id: str
    reason: str
    scheme: str = "none"
    detail: Optional[str] = None

    def as_dict(self) -> dict:
        line = {
            "ts": datetime.now(timezone.utc).isoformat(),
            "user_id": self.user_id,
            "reason": self.reason,
            "scheme": self.scheme,
        }
        if self.detail:
            line["detail"] = self.detail
        return line


def write(path: Optional[str], record: Record) -> None:
    """Append ``record`` to ``path`` as one JSON line."""
    if not path:
        return
    line = json.dumps(record.as_dict(), ensure_ascii=False, sort_keys=True)
    directory = os.path.dirname(os.path.abspath(path))
    if directory:
        os.makedirs(directory, exist_ok=True)
    with open(path, "a", encoding="utf-8") as handle:
        handle.write(line + "\n")
