"""Restore orchestration: read a manifest, unwrap the key, read the archive."""

from __future__ import annotations

import os
from typing import Any

from ..slotfmt import manifest as manifest_mod
from .cache import MasterKeyCache
from .unwrap import unwrap_master


class RestoreError(Exception):
    """A restore could not be completed."""


class RestorePlan:
    """What a restore would do, without writing anything."""

    def __init__(self, archive_id: str, slot_id: str, master_key: bytes) -> None:
        self.archive_id = archive_id
        self.slot_id = slot_id
        self.master_key = master_key


class Runner:
    """Restores archives by unwrapping the master key from a manifest."""

    def __init__(
        self,
        store: Any,
        *,
        kms: Any = None,
        recovery: Any = None,
        cache: MasterKeyCache | None = None,
    ) -> None:
        self.store = store
        self.kms = kms
        self.recovery = recovery
        self.cache = cache if cache is not None else MasterKeyCache()

    def _unwrap(
        self,
        manifest: dict[str, Any],
        *,
        passphrase: str | None,
    ) -> tuple[bytes, str]:
        archive_id = str(manifest["archive_id"])
        digest = manifest_mod.compute_digest(manifest)
        cached = self.cache.get_for_manifest(archive_id, digest)
        if cached is not None:
            return cached.master_key, cached.slot_id
        result = unwrap_master(
            manifest,
            kms=self.kms,
            recovery=self.recovery,
            passphrase=passphrase,
        )
        self.cache.invalidate_stale(archive_id, digest)
        self.cache.put(
            archive_id,
            digest,
            result.slot_id,
            result.master_key,
        )
        return result.master_key, result.slot_id

    def plan(
        self, manifest_path: str | os.PathLike[str], *, passphrase: str | None = None
    ) -> RestorePlan:
        manifest = manifest_mod.load(manifest_path)
        archive_id = str(manifest["archive_id"])
        master_key, slot_id = self._unwrap(manifest, passphrase=passphrase)
        return RestorePlan(archive_id, slot_id, master_key)

    def restore(
        self,
        manifest_path: str | os.PathLike[str],
        destination: str | os.PathLike[str],
        *,
        passphrase: str | None = None,
    ) -> str:
        manifest = manifest_mod.load(manifest_path)
        archive_id = str(manifest["archive_id"])
        master_key, _slot_id = self._unwrap(manifest, passphrase=passphrase)
        payload = self.store.read(archive_id, master_key)
        with open(destination, "wb") as handle:
            handle.write(payload)
        return str(destination)
