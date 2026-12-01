"""Runtime configuration for the unified-account credential library."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Sequence


@dataclass(frozen=True)
class Config:
    """Pepper ring and current signing policy.

    ``peppers`` is ordered; a record stores the index (``pv``) of the pepper
    that was used when the record was written.  ``active`` points at the
    version used for newly signed records.
    """

    peppers: Sequence[bytes]
    active: int = 0
    scheme: str = "scrypt"
    scrypt_n: int = 16384
    scrypt_r: int = 8
    scrypt_p: int = 1

    @classmethod
    def from_dict(cls, data: Mapping[str, Any]) -> "Config":
        peppers = data.get("peppers", ())
        encoded: list[bytes] = []
        for item in peppers:
            if isinstance(item, bytes):
                encoded.append(item)
            else:
                encoded.append(str(item).encode("utf-8"))
        ring = tuple(encoded)
        active = int(data.get("active", 0))
        if not ring:
            raise ValueError("pepper ring must contain at least one pepper")
        if not 0 <= active < len(ring):
            raise ValueError("active pepper index is outside the pepper ring")
        return cls(
            peppers=ring,
            active=active,
            scheme=str(data.get("scheme", "scrypt")),
            scrypt_n=int(data.get("scrypt_n", 16384)),
            scrypt_r=int(data.get("scrypt_r", 8)),
            scrypt_p=int(data.get("scrypt_p", 1)),
        )

    def active_pepper(self) -> bytes:
        return self.peppers[self.active]
