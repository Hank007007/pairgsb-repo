"""In-process cache of unwrapped master keys."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Dict, Optional, Tuple

CacheKey = Tuple[str, str, str]


@dataclass(frozen=True)
class CacheEntry:
    """One cached master key, tied to the manifest and slot it came from."""

    archive_id: str
    manifest_digest: str
    slot_id: str
    master_key: bytes

    @property
    def key(self) -> CacheKey:
        return (self.archive_id, self.manifest_digest, self.slot_id)


class MasterKeyCache:
    """A bounded-by-nothing, process-local cache of master keys."""

    def __init__(self) -> None:
        self._entries: Dict[CacheKey, CacheEntry] = {}
        self._order: list[CacheKey] = []

    def get(
        self, archive_id: str, manifest_digest: str, slot_id: str
    ) -> Optional[bytes]:
        entry = self._entries.get((archive_id, manifest_digest, slot_id))
        return None if entry is None else entry.master_key

    def put(
        self,
        archive_id: str,
        manifest_digest: str,
        slot_id: str,
        master_key: bytes,
    ) -> None:
        key = (archive_id, manifest_digest, slot_id)
        self._entries[key] = CacheEntry(
            archive_id=archive_id,
            manifest_digest=manifest_digest,
            slot_id=slot_id,
            master_key=bytes(master_key),
        )
        if key in self._order:
            self._order.remove(key)
        self._order.append(key)

    def get_for_manifest(
        self, archive_id: str, manifest_digest: str
    ) -> Optional[CacheEntry]:
        """Return an entry for *archive_id* tied to *manifest_digest*, if any."""
        for key in reversed(self._order):
            if key[0] == archive_id and key[1] == manifest_digest:
                return self._entries[key]
        return None

    def invalidate_stale(self, archive_id: str, manifest_digest: str) -> int:
        """Drop entries for *archive_id* not tied to *manifest_digest*."""
        doomed = [
            key
            for key in self._order
            if key[0] == archive_id and key[1] != manifest_digest
        ]
        for key in doomed:
            del self._entries[key]
            self._order.remove(key)
        return len(doomed)

    def invalidate_archive(self, archive_id: str) -> int:
        """Drop every entry belonging to *archive_id*; return how many went."""
        doomed = [key for key in self._order if key[0] == archive_id]
        for key in doomed:
            del self._entries[key]
            self._order.remove(key)
        return len(doomed)

    def invalidate_slot(self, archive_id: str, slot_id: str) -> int:
        doomed = [key for key in self._order if key[0] == archive_id and key[2] == slot_id]
        for key in doomed:
            del self._entries[key]
            self._order.remove(key)
        return len(doomed)

    def clear(self) -> None:
        self._entries.clear()
        self._order.clear()

    def __len__(self) -> int:
        return len(self._entries)
