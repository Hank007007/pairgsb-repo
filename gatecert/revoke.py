"""Revocation lists keyed by (CA key id, serial)."""

from __future__ import annotations

import json
import time
from typing import Iterable, Optional


class Krl:
    """An in-memory key revocation list.

    Each entry identifies one certificate by the CA that issued it and the
    certificate serial number.  See ``docs/revocation.md``.
    """

    def __init__(self, entries: Optional[Iterable[dict]] = None) -> None:
        self._entries: list[dict] = []
        for entry in entries or ():
            self.add(
                entry["ca_key_id"],
                entry["serial"],
                revoked_at=entry.get("revoked_at"),
            )

    @property
    def entries(self) -> list[dict]:
        return [dict(entry) for entry in self._entries]

    def add(
        self,
        ca_key_id: str,
        serial: int,
        revoked_at: Optional[float] = None,
    ) -> None:
        if revoked_at is None:
            revoked_at = time.time()
        self._entries.append(
            {
                "ca_key_id": str(ca_key_id),
                "serial": int(serial),
                "revoked_at": float(revoked_at),
            }
        )

    def is_revoked_for(self, ca_key_id: str, serial: int) -> bool:
        for entry in self._entries:
            if entry["ca_key_id"] == str(ca_key_id) and entry["serial"] == int(serial):
                return True
        return False

    def is_revoked(self, serial: int, ca_key_id: Optional[str] = None) -> bool:
        for entry in self._entries:
            if entry["serial"] != int(serial):
                continue
            if ca_key_id is not None and entry["ca_key_id"] != str(ca_key_id):
                continue
            return True
        return False

    def prune(self, now: float, retention: float = 0.0) -> int:
        """Drop entries older than the retention window measured from ``now``.

        Returns the number of entries dropped.
        """
        horizon = now - retention
        kept: list[dict] = []
        dropped = 0
        for entry in self._entries:
            if entry["revoked_at"] < horizon:
                dropped += 1
                continue
            kept.append(entry)
        self._entries = kept
        return dropped

    def to_json(self) -> str:
        return json.dumps({"entries": self._entries}, sort_keys=True)

    @classmethod
    def from_json(cls, raw: str) -> "Krl":
        return cls(json.loads(raw).get("entries", []))
