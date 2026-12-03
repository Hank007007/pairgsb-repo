"""Archive storage adapter and an in-memory fake."""

from __future__ import annotations

import hashlib
from typing import Dict, Protocol

from .slotfmt.keywrap import stream_xor


class ArchiveError(Exception):
    """Base class for archive store problems."""


class ArchiveNotFound(ArchiveError):
    """The requested archive is not present in the store."""


class ArchiveStore(Protocol):
    """Stores opaque archive payloads encrypted under a master key."""

    def put(self, archive_id: str, payload: bytes, master_key: bytes) -> str: ...

    def read(self, archive_id: str, master_key: bytes) -> bytes: ...

    def exists(self, archive_id: str) -> bool: ...


class FakeArchiveStore:
    """In-memory archive store encrypted with a keystream from the master key."""

    def __init__(self) -> None:
        self._blobs: Dict[str, bytes] = {}

    @staticmethod
    def _domain(archive_id: str) -> bytes:
        return b"archive/" + archive_id.encode("utf-8")

    def put(self, archive_id: str, payload: bytes, master_key: bytes) -> str:
        blob = stream_xor(master_key, bytes(payload), domain=self._domain(archive_id))
        self._blobs[archive_id] = blob
        return hashlib.sha256(blob).hexdigest()

    def read(self, archive_id: str, master_key: bytes) -> bytes:
        if archive_id not in self._blobs:
            raise ArchiveNotFound(archive_id)
        return stream_xor(
            master_key, self._blobs[archive_id], domain=self._domain(archive_id)
        )

    def exists(self, archive_id: str) -> bool:
        return archive_id in self._blobs
